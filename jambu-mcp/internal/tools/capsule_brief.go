// Package tools implementa Prompt Capsules determinísticas e o Brief unificado (ADR 0012).
package tools

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	capsuleDefaultMaxChars = 12000
	capsuleHardMaxChars    = 24000
	briefDefaultStaleDias  = 30
	briefDefaultMaxTarefas = 10
	briefDefaultMaxADRs    = 5
)

var (
	capsuleCoreSlots    = []string{"identidade", "preferencias", "restricoes", "principios"}
	capsuleProjectSlots = []string{"estado-atual", "decisoes", "perguntas-abertas"}
)

// CapsuleResponse é a projeção determinística de contexto para prompt caching (ADR 0012).
type CapsuleResponse struct {
	Target         string   `json:"target"`
	Populated      bool     `json:"populated"`
	Complete       bool     `json:"complete"`
	ETag           string   `json:"etag,omitempty"`
	CharCount      int      `json:"char_count"`
	MaxChars       int      `json:"max_chars"`
	IncludedSlots  []string `json:"included_slots"`
	DuplicateSlots []string `json:"duplicate_slots,omitempty"`
	OmittedSlots   []string `json:"omitted_slots,omitempty"`
	Text           string   `json:"text"`
}

// RegistrarToolsCapsuleBrief adiciona as tools jambu_core_prompt_capsule e jambu_core_brief ao MCP.
func RegistrarToolsCapsuleBrief(s *server.MCPServer, paths *config.Paths) {
	toolCapsule := mcp.NewTool("jambu_core_prompt_capsule",
		mcp.WithDescription("Retorna uma projeção determinística e só-leitura (Prompt Capsule) com orçamento fixo de caracteres e ETag SHA-256 sem timestamps/IDs, otimizada para prompt caching (ADR 0012)."),
		mcp.WithString("escopo", mcp.Description("Escopo da cápsula: 'core' (padrão) ou 'project:<slug>' (ex: 'project:mesachef')")),
		mcp.WithNumber("max_chars", mcp.Description("Orçamento máximo de caracteres (padrão: 12000, máximo: 24000)")),
		mcp.WithBoolean("incluir_etag", mcp.Description("Incluir ETag SHA-256 do texto determinístico (padrão: true)")),
	)

	s.AddTool(toolCapsule, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		escopo := strings.TrimSpace(request.GetString("escopo", "core"))
		if escopo == "" {
			escopo = "core"
		}
		maxChars := int(request.GetFloat("max_chars", capsuleDefaultMaxChars))
		if maxChars <= 0 {
			maxChars = capsuleDefaultMaxChars
		}
		if maxChars > capsuleHardMaxChars {
			maxChars = capsuleHardMaxChars
		}
		incluirETag := request.GetBool("incluir_etag", true)

		resp, err := montarPromptCapsule(paths, escopo, maxChars, incluirETag)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		dados, err := json.MarshalIndent(resp, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao serializar prompt capsule: %v", err)), nil
		}
		return mcp.NewToolResultText(string(dados)), nil
	})

	toolBrief := mcp.NewTool("jambu_core_brief",
		mcp.WithDescription("Resumo de bordo unificado (ADR 0012): agrega em uma chamada os conflitos pendentes, tarefas abertas em tasks/todo.md, fatos ativos stale e últimos ADRs."),
		mcp.WithNumber("stale_dias", mcp.Description("Dias sem revisão para considerar um fato ativo como stale (padrão: 30)")),
		mcp.WithNumber("limite_tarefas", mcp.Description("Máximo de tarefas abertas a exibir (padrão: 10)")),
		mcp.WithNumber("limite_adrs", mcp.Description("Máximo de ADRs recentes a exibir (padrão: 5)")),
	)

	s.AddTool(toolBrief, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		staleDias := int(request.GetFloat("stale_dias", briefDefaultStaleDias))
		if staleDias < 1 {
			staleDias = briefDefaultStaleDias
		}
		limiteTarefas := int(request.GetFloat("limite_tarefas", briefDefaultMaxTarefas))
		if limiteTarefas < 1 {
			limiteTarefas = briefDefaultMaxTarefas
		}
		limiteADRs := int(request.GetFloat("limite_adrs", briefDefaultMaxADRs))
		if limiteADRs < 1 {
			limiteADRs = briefDefaultMaxADRs
		}

		saida := gerarBriefJambu(paths, time.Now().UTC(), staleDias, limiteTarefas, limiteADRs)
		return mcp.NewToolResultText(saida), nil
	})
}

func montarPromptCapsule(paths *config.Paths, escopo string, maxChars int, incluirETag bool) (CapsuleResponse, error) {
	if paths == nil {
		return CapsuleResponse{}, fmt.Errorf("caminhos do Jambu Core não configurados")
	}

	escopoLower := strings.ToLower(strings.TrimSpace(escopo))
	var slotsOrdem []string
	var slotValues map[string]string
	var duplicateSlots []string
	var target string

	switch {
	case escopoLower == "core":
		target = "core"
		slotsOrdem = capsuleCoreSlots
		slotValues, duplicateSlots = coletarSlotsCore(paths)
	case strings.HasPrefix(escopoLower, "project:"):
		slug := strings.TrimSpace(strings.TrimPrefix(escopoLower, "project:"))
		if slug == "" {
			return CapsuleResponse{}, fmt.Errorf("escopo inválido: informe 'project:<slug>'")
		}
		target = "project:" + slug
		slotsOrdem = capsuleProjectSlots
		slotValues, duplicateSlots = coletarSlotsProjeto(paths, slug)
	default:
		return CapsuleResponse{}, fmt.Errorf("escopo inválido '%s': use 'core' ou 'project:<slug>'", escopo)
	}

	dupSet := make(map[string]bool, len(duplicateSlots))
	for _, s := range duplicateSlots {
		dupSet[s] = true
	}

	var partes []string
	var included []string
	var omitted []string
	totalChars := 0
	orcamentoEsgotado := false

	for _, slot := range slotsOrdem {
		if dupSet[slot] {
			continue
		}
		val := strings.TrimSpace(slotValues[slot])
		if val == "" {
			continue
		}
		bloco := fmt.Sprintf("[%s]\n%s", slot, val)
		sepLen := 0
		if len(partes) > 0 {
			sepLen = 2 // "\n\n"
		}
		if orcamentoEsgotado || totalChars+sepLen+len(bloco) > maxChars {
			orcamentoEsgotado = true
			omitted = append(omitted, slot)
			continue
		}
		partes = append(partes, bloco)
		included = append(included, slot)
		totalChars += sepLen + len(bloco)
	}

	text := strings.Join(partes, "\n\n")
	resp := CapsuleResponse{
		Target:         target,
		Populated:      len(included) > 0,
		Complete:       len(included) > 0 && len(duplicateSlots) == 0 && len(omitted) == 0,
		CharCount:      len(text),
		MaxChars:       maxChars,
		IncludedSlots:  included,
		DuplicateSlots: duplicateSlots,
		OmittedSlots:   omitted,
		Text:           text,
	}
	if incluirETag && text != "" {
		sum := sha256.Sum256([]byte(text))
		resp.ETag = "sha256:" + hex.EncodeToString(sum[:])
	}
	return resp, nil
}

func coletarSlotsCore(paths *config.Paths) (map[string]string, []string) {
	slots := make(map[string]string)
	duplicados := make([]string, 0)

	// 1. Fatos ativos explícitos (subject "core" ou "lucy") têm precedência e detectam colisão.
	fatosBySlot := make(map[string][]string)
	if storePath := caminhoStoreFatos(paths); storePath != "" {
		if st, err := carregarStoreFatos(storePath); err == nil {
			for _, f := range st.Facts {
				if f.Status != fatoStatusActive {
					continue
				}
				subj := strings.ToLower(strings.TrimSpace(f.Subject))
				if subj != "core" && subj != "lucy" {
					continue
				}
				pred := strings.ToLower(strings.TrimSpace(f.Predicate))
				for _, slot := range capsuleCoreSlots {
					if pred == slot {
						fatosBySlot[slot] = appendUniqueString(fatosBySlot[slot], strings.TrimSpace(f.Object))
					}
				}
			}
		}
	}

	for _, slot := range capsuleCoreSlots {
		vals := fatosBySlot[slot]
		if len(vals) > 1 {
			duplicados = append(duplicados, slot)
			continue
		}
		if len(vals) == 1 {
			slots[slot] = vals[0]
		}
	}

	dupSet := make(map[string]bool, len(duplicados))
	for _, d := range duplicados {
		dupSet[d] = true
	}

	// 2. Fallback determinístico a partir dos módulos Markdown (ADR 0003).
	if paths.MemoriaModularDir != "" {
		regrasPath := filepath.Clean(filepath.Join(paths.MemoriaModularDir, "02_regras_e_politicas.md"))
		if raw, err := os.ReadFile(regrasPath); err == nil { // #nosec G304 -- caminho controlado dentro de MemoriaModularDir
			conteudo := string(raw)
			if !dupSet["identidade"] && slots["identidade"] == "" {
				if s := extrairSecaoMarkdownPorTitulo(conteudo, "Identidade"); s != "" {
					slots["identidade"] = s
				}
			}
			if !dupSet["restricoes"] && slots["restricoes"] == "" {
				if s := extrairSecaoMarkdownPorTitulo(conteudo, "Proibições Absolutas"); s != "" {
					slots["restricoes"] = s
				}
			}
		}

		stackPath := filepath.Clean(filepath.Join(paths.MemoriaModularDir, "01_stack_e_arquitetura.md"))
		if raw, err := os.ReadFile(stackPath); err == nil { // #nosec G304 -- caminho controlado dentro de MemoriaModularDir
			if !dupSet["preferencias"] && slots["preferencias"] == "" {
				slots["preferencias"] = limparTextoParaCapsula(string(raw))
			}
		}
	}

	return slots, duplicados
}

func coletarSlotsProjeto(paths *config.Paths, slug string) (map[string]string, []string) {
	slots := make(map[string]string)
	duplicados := make([]string, 0)

	// 1. Fatos ativos associados ao projeto (subject == slug ou evidencia contém slug)
	estadoLines := make([]string, 0)
	decisoesLines := make([]string, 0)
	perguntasLines := make([]string, 0)
	fatosDiretos := make(map[string][]string)

	if storePath := caminhoStoreFatos(paths); storePath != "" {
		if st, err := carregarStoreFatos(storePath); err == nil {
			for _, f := range st.Facts {
				if f.Status != fatoStatusActive {
					continue
				}
				subj := strings.ToLower(strings.TrimSpace(f.Subject))
				evid := strings.ToLower(strings.TrimSpace(f.Evidence))
				if subj != slug && !strings.Contains(subj, slug) && !strings.Contains(evid, slug) {
					continue
				}
				pred := strings.ToLower(strings.TrimSpace(f.Predicate))
				switch pred {
				case "estado-atual", "decisoes", "perguntas-abertas":
					fatosDiretos[pred] = appendUniqueString(fatosDiretos[pred], strings.TrimSpace(f.Object))
				default:
					estadoLines = append(estadoLines, fmt.Sprintf("- %s.%s: %s", f.Subject, f.Predicate, f.Object))
				}
			}
		}
	}

	sort.Strings(estadoLines)
	dupSet := make(map[string]bool)
	for _, slot := range capsuleProjectSlots {
		if vals := fatosDiretos[slot]; len(vals) > 1 {
			duplicados = append(duplicados, slot)
			dupSet[slot] = true
		} else if len(vals) == 1 {
			slots[slot] = vals[0]
		}
	}

	// 2. Tarefas abertas em tasks/todo.md relacionadas ao slug
	if paths.JambuCoreDir != "" {
		for _, t := range extrairTarefasAbertas(filepath.Join(paths.JambuCoreDir, "tasks", "todo.md"), 20) {
			if strings.Contains(strings.ToLower(t), slug) {
				perguntasLines = append(perguntasLines, "- "+t)
			}
		}
	}
	sort.Strings(perguntasLines)

	// 3. ADRs relacionados ao slug (título ou nome de arquivo)
	if paths.ADRsDir != "" {
		for _, adr := range listarADRsResumo(paths.ADRsDir, 50) {
			if strings.Contains(strings.ToLower(adr), slug) {
				decisoesLines = append(decisoesLines, "- "+adr)
			}
		}
	}
	sort.Strings(decisoesLines)

	if !dupSet["estado-atual"] && slots["estado-atual"] == "" && len(estadoLines) > 0 {
		slots["estado-atual"] = strings.Join(estadoLines, "\n")
	}
	if !dupSet["decisoes"] && slots["decisoes"] == "" && len(decisoesLines) > 0 {
		slots["decisoes"] = strings.Join(decisoesLines, "\n")
	}
	if !dupSet["perguntas-abertas"] && slots["perguntas-abertas"] == "" && len(perguntasLines) > 0 {
		slots["perguntas-abertas"] = strings.Join(perguntasLines, "\n")
	}

	return slots, duplicados
}

func gerarBriefJambu(paths *config.Paths, agora time.Time, staleDias, limiteTarefas, limiteADRs int) string {
	var sb strings.Builder
	sb.WriteString("# Resumo de Bordo — Jambu Core Brief\n\n")

	if paths == nil {
		sb.WriteString("Caminhos do Jambu Core não configurados.\n")
		return sb.String()
	}

	// 1. Conflitos pendentes e fatos stale
	var conflitos []Fato
	var stale []Fato
	limiteStale := agora.AddDate(0, 0, -staleDias)

	if storePath := caminhoStoreFatos(paths); storePath != "" {
		if st, err := carregarStoreFatos(storePath); err == nil {
			for _, f := range st.Facts {
				switch f.Status {
				case fatoStatusPendingConflict:
					conflitos = append(conflitos, f)
				case fatoStatusActive:
					if dt, ok := dataReferenciaFato(f); ok && dt.Before(limiteStale) {
						stale = append(stale, f)
					}
				}
			}
		}
	}

	sb.WriteString(fmt.Sprintf("## 1. Conflitos Pendentes (%d)\n", len(conflitos)))
	if len(conflitos) == 0 {
		sb.WriteString("- Nenhum conflito aguardando aprovação humana.\n")
	} else {
		for _, c := range conflitos {
			sb.WriteString(fmt.Sprintf("- `%s` (%s, %s) = `%s` [desafia `%s`, origem: `%s`]\n", c.ID, c.Subject, c.Predicate, c.Object, c.ConflictsID, c.SourceAgent))
		}
	}

	// 2. Tarefas abertas
	todoPath := ""
	if paths.JambuCoreDir != "" {
		todoPath = filepath.Join(paths.JambuCoreDir, "tasks", "todo.md")
	}
	tarefas := extrairTarefasAbertas(todoPath, limiteTarefas)
	sb.WriteString(fmt.Sprintf("\n## 2. Tarefas Abertas (exibindo até %d)\n", limiteTarefas))
	if len(tarefas) == 0 {
		sb.WriteString("- Nenhuma tarefa aberta encontrada em `tasks/todo.md`.\n")
	} else {
		for _, t := range tarefas {
			sb.WriteString("- " + t + "\n")
		}
	}

	// 3. Fatos ativos stale
	sb.WriteString(fmt.Sprintf("\n## 3. Fatos Stale (> %d dias) (%d)\n", staleDias, len(stale)))
	if len(stale) == 0 {
		sb.WriteString("- Nenhum fato ativo vencendo o limite de revisão.\n")
	} else {
		maxShow := len(stale)
		if maxShow > 10 {
			maxShow = 10
		}
		for _, f := range stale[:maxShow] {
			sb.WriteString(fmt.Sprintf("- `%s` (%s, %s) = `%s` [valid_from=%s]\n", f.ID, f.Subject, f.Predicate, f.Object, f.ValidFrom))
		}
		if len(stale) > maxShow {
			sb.WriteString(fmt.Sprintf("- ... e mais %d fato(s).\n", len(stale)-maxShow))
		}
	}

	// 4. Últimos ADRs
	adrs := listarADRsResumo(paths.ADRsDir, limiteADRs)
	sb.WriteString(fmt.Sprintf("\n## 4. ADRs Recentes (exibindo até %d)\n", limiteADRs))
	if len(adrs) == 0 {
		sb.WriteString("- Nenhum ADR encontrado.\n")
	} else {
		for _, a := range adrs {
			sb.WriteString("- " + a + "\n")
		}
	}

	return sb.String()
}

func dataReferenciaFato(f Fato) (time.Time, bool) {
	if f.RecordedAt != "" {
		if t, err := time.Parse(time.RFC3339, f.RecordedAt); err == nil {
			return t, true
		}
	}
	if f.ValidFrom != "" {
		if t, err := time.Parse("2006-01-02", f.ValidFrom); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func extrairTarefasAbertas(todoPath string, limite int) []string {
	if todoPath == "" || limite <= 0 {
		return nil
	}
	f, err := os.Open(filepath.Clean(todoPath)) // #nosec G304 -- caminho controlado dentro de JambuCoreDir
	if err != nil {
		return nil
	}
	defer func() { _ = f.Close() }()

	var tarefas []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linha := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(linha, "- [ ] ") {
			item := strings.TrimSpace(strings.TrimPrefix(linha, "- [ ] "))
			if item != "" {
				tarefas = append(tarefas, item)
				if len(tarefas) >= limite {
					break
				}
			}
		}
	}
	return tarefas
}

func listarADRsResumo(adrsDir string, limite int) []string {
	if adrsDir == "" || limite <= 0 {
		return nil
	}
	entries, err := os.ReadDir(filepath.Clean(adrsDir))
	if err != nil {
		return nil
	}
	var nomes []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || strings.HasPrefix(e.Name(), "0000-") {
			continue
		}
		nomes = append(nomes, e.Name())
	}
	sort.Sort(sort.Reverse(sort.StringSlice(nomes)))
	if len(nomes) > limite {
		nomes = nomes[:limite]
	}

	var resumo []string
	for _, nome := range nomes {
		titulo := strings.TrimSuffix(nome, ".md")
		raw, err := os.ReadFile(filepath.Clean(filepath.Join(adrsDir, nome))) // #nosec G304 -- restrito ao adrsDir
		if err == nil {
			for _, linha := range strings.Split(string(raw), "\n") {
				l := strings.TrimSpace(linha)
				if strings.HasPrefix(l, "# ") {
					titulo = strings.TrimSpace(strings.TrimPrefix(l, "# "))
					break
				}
			}
		}
		resumo = append(resumo, fmt.Sprintf("`%s` — %s", nome, titulo))
	}
	return resumo
}

func extrairSecaoMarkdownPorTitulo(conteudo, trechoTitulo string) string {
	alvo := strings.ToLower(trechoTitulo)
	linhas := strings.Split(conteudo, "\n")
	emSecao := false
	var coletadas []string
	for _, linha := range linhas {
		trim := strings.TrimSpace(linha)
		if strings.HasPrefix(trim, "## ") {
			if emSecao {
				break
			}
			if strings.Contains(strings.ToLower(trim), alvo) {
				emSecao = true
				continue
			}
		}
		if emSecao && trim != "" {
			coletadas = append(coletadas, trim)
		}
	}
	return strings.TrimSpace(strings.Join(coletadas, "\n"))
}

func limparTextoParaCapsula(raw string) string {
	var linhas []string
	for _, l := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(l)
		if trim != "" {
			linhas = append(linhas, trim)
		}
	}
	return strings.Join(linhas, "\n")
}

func appendUniqueString(slice []string, val string) []string {
	if val == "" {
		return slice
	}
	for _, s := range slice {
		if s == val {
			return slice
		}
	}
	return append(slice, val)
}
