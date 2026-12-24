// Package tools implementa o store bi-temporal de fatos e fila de conflitos (ADR 0011).
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	fatoStatusActive          = "active"
	fatoStatusSuperseded      = "superseded"
	fatoStatusPendingConflict = "pending_conflict"
	fatoStatusRejected        = "rejected"
)

// FatoEvento registra uma transição de estado auditável para history/undo (ADR 0012).
type FatoEvento struct {
	At         string `json:"at"`
	Action     string `json:"action"` // created, conflict_approved, conflict_rejected, refreshed, undo
	Actor      string `json:"actor"`
	PrevStatus string `json:"prev_status,omitempty"`
	NewStatus  string `json:"new_status,omitempty"`
	PrevValTo  string `json:"prev_valid_to,omitempty"`
	PrevRecAt  string `json:"prev_recorded_at,omitempty"`
}

// Fato representa uma afirmação bi-temporal na memória compartilhada do Jambu Core.
type Fato struct {
	ID          string       `json:"id"`
	Subject     string       `json:"subject"`
	Predicate   string       `json:"predicate"`
	Object      string       `json:"object"`
	ValidFrom   string       `json:"valid_from"`             // YYYY-MM-DD (tempo real / valid time)
	ValidTo     string       `json:"valid_to,omitempty"`     // YYYY-MM-DD (vazio enquanto vigente)
	RecordedAt  string       `json:"recorded_at"`            // RFC3339 (tempo de gravação / transaction time)
	SourceAgent string       `json:"source_agent"`           // Origem do registro (ex: lucy, subagente, whatsapp)
	Evidence    string       `json:"evidence,omitempty"`     // Fonte ou justificativa curta
	Status      string       `json:"status"`                 // active, superseded, pending_conflict, rejected
	ConflictsID string       `json:"conflicts_id,omitempty"` // ID do fato ativo desafiado quando pending_conflict
	ResolvedAt  string       `json:"resolved_at,omitempty"`
	ResolvedBy  string       `json:"resolved_by,omitempty"`
	History     []FatoEvento `json:"history,omitempty"`
}

type storeFatos struct {
	NextSeq int    `json:"next_seq"`
	Facts   []Fato `json:"facts"`
}

var fatosWriteMu sync.Mutex

func caminhoStoreFatos(paths *config.Paths) string {
	if paths == nil || paths.JambuCoreIADir == "" {
		return ""
	}
	return filepath.Clean(filepath.Join(paths.JambuCoreIADir, "memoria_fatos.json"))
}

// RegistrarToolsFatos adiciona as ferramentas de memória bi-temporal e fila de conflitos (ADR 0011).
func RegistrarToolsFatos(s *server.MCPServer, paths *config.Paths) {
	// 1. jambu_core_registrar_fato
	toolRegistrar := mcp.NewTool("jambu_core_registrar_fato",
		mcp.WithDescription("Registra um fato bi-temporal (subject, predicate, object). Se já houver fato ativo divergente para o mesmo (subject, predicate), NÃO sobrescreve: abre um item na fila pending_conflict para revisão humana."),
		mcp.WithString("subject", mcp.Required(), mcp.Description("Entidade/assunto (ex: 'evolution-go', 'jambu-mcp', 'oracle-vps')")),
		mcp.WithString("predicate", mcp.Required(), mcp.Description("Atributo/relação (ex: 'versao', 'transporte', 'porta', 'status')")),
		mcp.WithString("object", mcp.Required(), mcp.Description("Valor afirmado (ex: '0.7.2', 'stdio', '8085')")),
		mcp.WithString("valid_from", mcp.Description("Data de início da validade no mundo real YYYY-MM-DD (padrão: hoje)")),
		mcp.WithString("source_agent", mcp.Description("Agente/sessão de origem (padrão: 'lucy')")),
		mcp.WithString("evidence", mcp.Description("Evidência curta que embasa o fato")),
	)

	s.AddTool(toolRegistrar, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreFatos(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}

		subject, err := request.RequireString("subject")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'subject' é obrigatório."), nil
		}
		predicate, err := request.RequireString("predicate")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'predicate' é obrigatório."), nil
		}
		object, err := request.RequireString("object")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'object' é obrigatório."), nil
		}

		validFrom := strings.TrimSpace(request.GetString("valid_from", ""))
		sourceAgent := strings.TrimSpace(request.GetString("source_agent", "lucy"))
		evidence := strings.TrimSpace(request.GetString("evidence", ""))

		fato, conflito, err := registrarFatoNoStore(storePath, subject, predicate, object, validFrom, sourceAgent, evidence)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		if conflito {
			return mcp.NewToolResultText(fmt.Sprintf(
				"Conflito detectado para (%s, %s). O fato ativo `%s` permanece vigente; candidato `%s` salvo na fila `pending_conflict` para aprovação humana via `jambu_core_resolver_conflito`.",
				fato.Subject, fato.Predicate, fato.ConflictsID, fato.ID,
			)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf(
			"Fato `%s` registrado como `%s`: (%s, %s) = %s [valid_from=%s].",
			fato.ID, fato.Status, fato.Subject, fato.Predicate, fato.Object, fato.ValidFrom,
		)), nil
	})

	// 2. jambu_core_consultar_fatos
	toolConsultar := mcp.NewTool("jambu_core_consultar_fatos",
		mcp.WithDescription("Consulta fatos bi-temporais do Jambu Core filtrando por subject, predicate, status ou data histórica (as_of YYYY-MM-DD)."),
		mcp.WithString("subject", mcp.Description("Filtro opcional por entidade/assunto")),
		mcp.WithString("predicate", mcp.Description("Filtro opcional por atributo/relação")),
		mcp.WithString("as_of", mcp.Description("Data histórica YYYY-MM-DD para responder 'o que valia nessa data?'")),
		mcp.WithString("status", mcp.Description("Filtro de status opcional ('active', 'superseded', 'pending_conflict', 'rejected', 'todos')")),
	)

	s.AddTool(toolConsultar, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreFatos(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}

		subject := request.GetString("subject", "")
		predicate := request.GetString("predicate", "")
		asOf := request.GetString("as_of", "")
		status := request.GetString("status", "")

		saida, err := consultarFatosNoStore(storePath, subject, predicate, asOf, status)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(saida), nil
	})

	// 3. jambu_core_listar_conflitos
	toolConflitos := mcp.NewTool("jambu_core_listar_conflitos",
		mcp.WithDescription("Lista todos os fatos em estado pending_conflict aguardando resolução humana."),
	)

	s.AddTool(toolConflitos, func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreFatos(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}
		saida, err := listarConflitosNoStore(storePath)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(saida), nil
	})

	// 4. jambu_core_resolver_conflito
	toolResolver := mcp.NewTool("jambu_core_resolver_conflito",
		mcp.WithDescription("Resolve um conflito pendente da fila humana: 'aprovar' encerra o fato anterior (valid_to) e ativa o candidato; 'rejeitar' descarta o candidato mantendo o fato atual."),
		mcp.WithString("id", mcp.Required(), mcp.Description("ID do fato pending_conflict (ex: 'F-0002')")),
		mcp.WithString("acao", mcp.Required(), mcp.Description("Ação humana: 'aprovar' ou 'rejeitar'")),
		mcp.WithString("resolved_by", mcp.Description("Quem aprovou/rejeitou (padrão: 'humano')")),
	)

	s.AddTool(toolResolver, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreFatos(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}

		id, err := request.RequireString("id")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'id' é obrigatório."), nil
		}
		acao, err := request.RequireString("acao")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'acao' é obrigatório ('aprovar' ou 'rejeitar')."), nil
		}
		resolvedBy := strings.TrimSpace(request.GetString("resolved_by", "humano"))

		msg, err := resolverConflitoNoStore(storePath, id, acao, resolvedBy)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(msg), nil
	})
}

func carregarStoreFatos(storePath string) (*storeFatos, error) {
	// #nosec G304 -- caminho controlado dentro de JambuCoreIADir
	dados, err := os.ReadFile(storePath)
	if err != nil {
		if os.IsNotExist(err) {
			return &storeFatos{NextSeq: 1, Facts: []Fato{}}, nil
		}
		return nil, fmt.Errorf("erro ao ler store de fatos: %w", err)
	}
	var st storeFatos
	if err := json.Unmarshal(dados, &st); err != nil {
		return nil, fmt.Errorf("erro ao decodificar store de fatos: %w", err)
	}
	if st.NextSeq <= 0 {
		st.NextSeq = len(st.Facts) + 1
	}
	return &st, nil
}

func salvarStoreFatos(storePath string, st *storeFatos) error {
	// #nosec G301 -- diretorio restrito 0750
	if err := os.MkdirAll(filepath.Dir(storePath), 0750); err != nil {
		return fmt.Errorf("erro ao criar diretório do store de fatos: %w", err)
	}
	dados, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("erro ao serializar store de fatos: %w", err)
	}
	tmp := storePath + ".tmp"
	// #nosec G306 -- escrita segura com permissao restrita 0600
	if err := os.WriteFile(tmp, dados, 0600); err != nil {
		return fmt.Errorf("erro ao gravar arquivo temporário de fatos: %w", err)
	}
	if err := os.Rename(tmp, storePath); err != nil {
		return fmt.Errorf("erro ao substituir store de fatos de forma atômica: %w", err)
	}
	return nil
}

func validarCampoFato(nome, valor string, limite int) (string, error) {
	v := strings.TrimSpace(valor)
	if v == "" {
		return "", fmt.Errorf("o campo '%s' não pode ser vazio", nome)
	}
	if len(v) > limite {
		return "", fmt.Errorf("acesso negado: campo '%s' excede %d caracteres", nome, limite)
	}
	if segredoNoEstado.MatchString(v) {
		return "", fmt.Errorf("acesso negado: possível credencial, token ou senha detectada em '%s'", nome)
	}
	return strings.ReplaceAll(strings.ReplaceAll(v, "\r\n", " "), "\n", " "), nil
}

func registrarFatoNoStore(storePath, subject, predicate, object, validFrom, sourceAgent, evidence string) (Fato, bool, error) {
	subj, err := validarCampoFato("subject", subject, 120)
	if err != nil {
		return Fato{}, false, err
	}
	pred, err := validarCampoFato("predicate", predicate, 120)
	if err != nil {
		return Fato{}, false, err
	}
	obj, err := validarCampoFato("object", object, 500)
	if err != nil {
		return Fato{}, false, err
	}
	if segredoNoEstado.MatchString(pred + "=" + obj) {
		return Fato{}, false, fmt.Errorf("acesso negado: possível credencial, token ou senha detectada em (%s, %s)", subj, pred)
	}

	if evidence != "" {
		evidence, err = validarCampoFato("evidence", evidence, 500)
		if err != nil {
			return Fato{}, false, err
		}
	}

	if strings.TrimSpace(sourceAgent) == "" {
		sourceAgent = "lucy"
	} else {
		sourceAgent, err = validarCampoFato("source_agent", sourceAgent, 60)
		if err != nil {
			return Fato{}, false, err
		}
	}

	if strings.TrimSpace(validFrom) == "" {
		validFrom = time.Now().Format("2006-01-02")
	} else {
		if _, err := time.Parse("2006-01-02", validFrom); err != nil {
			return Fato{}, false, fmt.Errorf("valid_from inválido '%s': use YYYY-MM-DD", validFrom)
		}
	}

	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return Fato{}, false, err
	}

	// Verifica se já existe fato ativo para o mesmo (subject, predicate)
	var ativo *Fato
	for i := range st.Facts {
		f := &st.Facts[i]
		if f.Status == fatoStatusActive && strings.EqualFold(f.Subject, subj) && strings.EqualFold(f.Predicate, pred) {
			if strings.EqualFold(f.Object, obj) {
				// Idempotente: mesmo valor já está ativo
				return *f, false, nil
			}
			ativo = f
			break
		}
	}

	novo := Fato{
		ID:          fmt.Sprintf("F-%04d", st.NextSeq),
		Subject:     subj,
		Predicate:   pred,
		Object:      obj,
		ValidFrom:   validFrom,
		RecordedAt:  time.Now().UTC().Format(time.RFC3339),
		SourceAgent: sourceAgent,
		Evidence:    evidence,
		Status:      fatoStatusActive,
	}

	conflito := false
	if ativo != nil {
		novo.Status = fatoStatusPendingConflict
		novo.ConflictsID = ativo.ID
		conflito = true
	}

	st.NextSeq++
	st.Facts = append(st.Facts, novo)

	if err := salvarStoreFatos(storePath, st); err != nil {
		return Fato{}, false, err
	}
	return novo, conflito, nil
}

func consultarFatosNoStore(storePath, subject, predicate, asOf, status string) (string, error) {
	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return "", err
	}

	asOf = strings.TrimSpace(asOf)
	if asOf != "" {
		if _, err := time.Parse("2006-01-02", asOf); err != nil {
			return "", fmt.Errorf("as_of inválido '%s': use YYYY-MM-DD", asOf)
		}
	}

	subj := strings.ToLower(strings.TrimSpace(subject))
	pred := strings.ToLower(strings.TrimSpace(predicate))
	stat := strings.ToLower(strings.TrimSpace(status))
	if stat == "" && asOf == "" {
		stat = fatoStatusActive
	}

	var filtrados []Fato
	for _, f := range st.Facts {
		if subj != "" && !strings.Contains(strings.ToLower(f.Subject), subj) {
			continue
		}
		if pred != "" && !strings.Contains(strings.ToLower(f.Predicate), pred) {
			continue
		}
		if asOf != "" {
			// Em consulta temporal as_of, ignora rejeitados/pendentes e checa janela [valid_from, valid_to)
			if f.Status != fatoStatusActive && f.Status != fatoStatusSuperseded {
				continue
			}
			if f.ValidFrom > asOf {
				continue
			}
			if f.ValidTo != "" && f.ValidTo <= asOf {
				continue
			}
		} else if stat != "todos" && f.Status != stat {
			continue
		}
		filtrados = append(filtrados, f)
	}

	if len(filtrados) == 0 {
		return "Nenhum fato encontrado para os filtros informados.", nil
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("### 🕒 Fatos Bi-Temporais (%d resultado(s))\n\n", len(filtrados)))
	b.WriteString("| ID | Subject | Predicate | Object | Validade | Status | Origem |\n")
	b.WriteString("| :--- | :--- | :--- | :--- | :--- | :--- | :--- |\n")
	for _, f := range filtrados {
		validade := f.ValidFrom + " → atual"
		if f.ValidTo != "" {
			validade = f.ValidFrom + " → " + f.ValidTo
		}
		b.WriteString(fmt.Sprintf("| `%s` | %s | %s | %s | %s | `%s` | %s |\n",
			f.ID, f.Subject, f.Predicate, f.Object, validade, f.Status, f.SourceAgent))
	}
	return strings.TrimSpace(b.String()), nil
}

func listarConflitosNoStore(storePath string) (string, error) {
	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return "", err
	}

	porID := make(map[string]Fato, len(st.Facts))
	var pendentes []Fato
	for _, f := range st.Facts {
		porID[f.ID] = f
		if f.Status == fatoStatusPendingConflict {
			pendentes = append(pendentes, f)
		}
	}

	if len(pendentes) == 0 {
		return "Nenhum conflito pendente na fila de revisão humana.", nil
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("### ⚠️ Fila de Conflitos Pendentes (%d)\n", len(pendentes)))
	for _, p := range pendentes {
		atual := porID[p.ConflictsID]
		b.WriteString(fmt.Sprintf("\n- **`%s`** (%s, %s)\n", p.ID, p.Subject, p.Predicate))
		b.WriteString(fmt.Sprintf("  - Valor **ativo** (`%s`, origem `%s`): `%s`\n", atual.ID, atual.SourceAgent, atual.Object))
		b.WriteString(fmt.Sprintf("  - Valor **candidato** (`%s`, origem `%s`, desde `%s`): `%s`\n", p.ID, p.SourceAgent, p.ValidFrom, p.Object))
		if p.Evidence != "" {
			b.WriteString(fmt.Sprintf("  - Evidência: %s\n", p.Evidence))
		}
	}
	return strings.TrimSpace(b.String()), nil
}

func resolverConflitoNoStore(storePath, id, acao, resolvedBy string) (string, error) {
	id = strings.TrimSpace(id)
	acao = strings.ToLower(strings.TrimSpace(acao))
	if acao != "aprovar" && acao != "rejeitar" {
		return "", fmt.Errorf("ação inválida '%s': use 'aprovar' ou 'rejeitar'", acao)
	}
	if strings.TrimSpace(resolvedBy) == "" {
		resolvedBy = "humano"
	}

	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return "", err
	}

	idxCand := -1
	for i := range st.Facts {
		if strings.EqualFold(st.Facts[i].ID, id) {
			idxCand = i
			break
		}
	}
	if idxCand == -1 {
		return "", fmt.Errorf("fato '%s' não encontrado", id)
	}
	cand := &st.Facts[idxCand]
	if cand.Status != fatoStatusPendingConflict {
		return "", fmt.Errorf("fato '%s' não está em 'pending_conflict' (status atual: %s)", cand.ID, cand.Status)
	}

	agora := time.Now().UTC().Format(time.RFC3339)
	prevCandStatus := cand.Status
	cand.ResolvedAt = agora
	cand.ResolvedBy = resolvedBy

	if acao == "rejeitar" {
		cand.Status = fatoStatusRejected
		cand.History = append(cand.History, FatoEvento{
			At:         agora,
			Action:     "conflict_rejected",
			Actor:      resolvedBy,
			PrevStatus: prevCandStatus,
			NewStatus:  cand.Status,
		})
		if err := salvarStoreFatos(storePath, st); err != nil {
			return "", err
		}
		return fmt.Sprintf("Conflito `%s` rejeitado por %s. O fato ativo `%s` permanece vigente.", cand.ID, resolvedBy, cand.ConflictsID), nil
	}

	// aprovar: fecha o fato anterior com valid_to = cand.ValidFrom e ativa o candidato
	for i := range st.Facts {
		if st.Facts[i].ID == cand.ConflictsID && st.Facts[i].Status == fatoStatusActive {
			prevStatus := st.Facts[i].Status
			prevValTo := st.Facts[i].ValidTo
			st.Facts[i].Status = fatoStatusSuperseded
			st.Facts[i].ValidTo = cand.ValidFrom
			st.Facts[i].ResolvedAt = agora
			st.Facts[i].ResolvedBy = resolvedBy
			st.Facts[i].History = append(st.Facts[i].History, FatoEvento{
				At:         agora,
				Action:     "conflict_approved",
				Actor:      resolvedBy,
				PrevStatus: prevStatus,
				NewStatus:  st.Facts[i].Status,
				PrevValTo:  prevValTo,
			})
			break
		}
	}
	cand.Status = fatoStatusActive
	cand.History = append(cand.History, FatoEvento{
		At:         agora,
		Action:     "conflict_approved",
		Actor:      resolvedBy,
		PrevStatus: prevCandStatus,
		NewStatus:  cand.Status,
	})

	if err := salvarStoreFatos(storePath, st); err != nil {
		return "", err
	}
	return fmt.Sprintf("Conflito `%s` aprovado por %s. Fato anterior `%s` encerrado (valid_to=%s) e `%s` promovido a `active`.", cand.ID, resolvedBy, cand.ConflictsID, cand.ValidFrom, cand.ID), nil
}
