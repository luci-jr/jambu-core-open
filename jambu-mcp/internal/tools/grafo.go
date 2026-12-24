// Package tools implementa o grafo vivo de dependências e auditoria de impacto estilo GNN (ADR 0012).
package tools

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var (
	reWikilink    = regexp.MustCompile(`\[\[([^\]|#]+)(?:[|#][^\]]*)?\]\]`)
	reTarefaID    = regexp.MustCompile(`\[([A-Z0-9][A-Z0-9_-]{2,})\]`)
	reResponsavel = regexp.MustCompile(`@([a-zA-Z0-9_-]+)`)

	grafoCacheMu   sync.RWMutex
	grafoCacheSig  string
	grafoCacheData map[string]NoGrafo
)

// NoGrafo representa um componente ou artefato no grafo do ecossistema Jambu Core
type NoGrafo struct {
	ID                 string   `json:"id"`
	Tipo               string   `json:"tipo"`
	Caminho            string   `json:"caminho"`
	Descricao          string   `json:"descricao"`
	DependeDe          []string `json:"depende_de"`
	ImpactaDiretamente []string `json:"impacta_diretamente"`
	ChecklistAuditoria []string `json:"checklist_auditoria"`
}

// RegistrarToolGrafo adiciona a análise de impacto topológico do ecossistema ao servidor MCP
func RegistrarToolGrafo(s *server.MCPServer, paths *config.Paths) {
	toolGrafo := mcp.NewTool("jambu_core_auditar_impacto",
		mcp.WithDescription("Analisa o grafo vivo de dependências topológicas do ecossistema Jambu Core (ADR 0012). Combina nós semente de sistema com ADRs, [[wikilinks]] do Vault, fatos bi-temporais, tarefas abertas e snapshots de estado."),
		mcp.WithString("alvo", mcp.Required(), mcp.Description("Nome do arquivo, serviço, ADR, agente, tarefa ou 'todos' (ex: 'backup_jambu_core.sh', 'paths.go', '0012-prompt-capsule-brief-e-grafo-vivo-mcp-go', '@backend', 'MESACHEF-01', 'todos')")),
	)

	s.AddTool(toolGrafo, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		alvo, err := request.RequireString("alvo")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'alvo' é obrigatório."), nil
		}

		grafo := construirGrafoJambuCore(paths)
		alvoSanitizado := strings.ToLower(strings.TrimSpace(alvo))

		if alvoSanitizado == "todos" || alvoSanitizado == "lista" {
			ids := make([]string, 0, len(grafo))
			for id := range grafo {
				ids = append(ids, id)
			}
			sort.Strings(ids)

			var sb strings.Builder
			sb.WriteString("# 🌐 Grafo Vivo do Ecossistema Jambu Core (Topologia Completa)\n\n")
			sb.WriteString(fmt.Sprintf("Total de nós mapeados: **%d nós**\n\n", len(grafo)))
			for _, id := range ids {
				no := grafo[id]
				sb.WriteString(fmt.Sprintf("- **%s** (`%s`): %s\n", id, no.Tipo, no.Descricao))
			}
			sb.WriteString("\nConsulte um nó específico passando seu nome no parâmetro `alvo` para ver a análise de impacto detalhada.")
			return mcp.NewToolResultText(sb.String()), nil
		}

		noEncontrado, ok := buscarNo(grafo, alvoSanitizado)
		if !ok {
			return mcp.NewToolResultError(fmt.Sprintf("Nó '%s' não encontrado no grafo vivo do Jambu Core. Tente 'backup_jambu_core.sh', 'paths.go', 'memoria_lucy.md', '@lucy', um ADR/nota do Vault ou 'todos'.", alvo)), nil
		}

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("# 🛡️ Auditoria Topológica de Impacto — %s\n\n", noEncontrado.ID))
		sb.WriteString(fmt.Sprintf("- **Tipo do Nó:** `%s`\n", noEncontrado.Tipo))
		sb.WriteString(fmt.Sprintf("- **Localização:** `%s`\n", noEncontrado.Caminho))
		sb.WriteString(fmt.Sprintf("- **Papel do Componente:** %s\n\n", noEncontrado.Descricao))

		sb.WriteString("### 🔗 Dependências Diretas (O que este nó consome):\n")
		if len(noEncontrado.DependeDe) == 0 {
			sb.WriteString("- *Nenhuma dependência externa declarada (nó raiz).*\n")
		} else {
			for _, dep := range noEncontrado.DependeDe {
				sb.WriteString(fmt.Sprintf("- ➔ `%s`\n", dep))
			}
		}

		sb.WriteString("\n### ⚠️  Raio de Impacto (Quem pode quebrar se este nó sofrer alteração):\n")
		if len(noEncontrado.ImpactaDiretamente) == 0 {
			sb.WriteString("- *Nenhum dependente downstream registrado.*\n")
		} else {
			for _, imp := range noEncontrado.ImpactaDiretamente {
				sb.WriteString(fmt.Sprintf("- 💥 `%s`\n", imp))
			}
		}

		sb.WriteString("\n### 📋 Checklist Obrigatório Anti-Regressão:\n")
		if len(noEncontrado.ChecklistAuditoria) == 0 {
			sb.WriteString("1. [ ] Verificar nós impactados listados acima antes de alterar ou remover este artefato.\n")
		} else {
			for i, check := range noEncontrado.ChecklistAuditoria {
				sb.WriteString(fmt.Sprintf("%d. [ ] %s\n", i+1, check))
			}
		}

		return mcp.NewToolResultText(sb.String()), nil
	})
}

func buscarNo(grafo map[string]NoGrafo, alvo string) (NoGrafo, bool) {
	// 1. Match exato por ID (case-insensitive)
	for k, v := range grafo {
		if strings.EqualFold(k, alvo) {
			return v, true
		}
	}
	// 2. Match parcial por ID ou caminho (ordem determinística)
	ids := make([]string, 0, len(grafo))
	for k := range grafo {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	for _, k := range ids {
		v := grafo[k]
		if strings.Contains(strings.ToLower(k), alvo) || strings.Contains(strings.ToLower(v.Caminho), alvo) {
			return v, true
		}
	}
	return NoGrafo{}, false
}

func construirGrafoJambuCore(paths *config.Paths) map[string]NoGrafo {
	sig := calcularAssinaturaGrafo(paths)
	if sig != "" {
		grafoCacheMu.RLock()
		if grafoCacheSig == sig && grafoCacheData != nil {
			copia := clonarMapaGrafo(grafoCacheData)
			grafoCacheMu.RUnlock()
			return copia
		}
		grafoCacheMu.RUnlock()
	}

	g := construirSementeGrafo(paths)
	if paths == nil {
		return g
	}

	// Camada 2: ADRs e Vault ([[wikilinks]])
	if paths.ADRsDir != "" {
		ingerirMarkdownNoGrafo(g, paths.ADRsDir, "ADR / Decisão Arquitetural")
	}
	if paths.VaultDir != "" {
		ingerirMarkdownNoGrafo(g, paths.VaultDir, "Nota do Vault")
	}

	// Camada 3: Fatos bi-temporais (agentes/memoria_fatos.json)
	ingerirFatosNoGrafo(g, paths)

	// Camada 4: Tarefas abertas (tasks/todo.md) e snapshots (agentes/estado_tarefas/)
	if paths.JambuCoreDir != "" {
		ingerirTarefasNoGrafo(g, filepath.Join(paths.JambuCoreDir, "tasks", "todo.md"))
	}
	if paths.EstadosDir != "" {
		ingerirEstadoTarefasNoGrafo(g, paths.EstadosDir)
	}

	if sig != "" {
		grafoCacheMu.Lock()
		grafoCacheSig = sig
		grafoCacheData = clonarMapaGrafo(g)
		grafoCacheMu.Unlock()
	}

	return g
}

func clonarMapaGrafo(orig map[string]NoGrafo) map[string]NoGrafo {
	dst := make(map[string]NoGrafo, len(orig))
	for k, v := range orig {
		cp := v
		if len(v.DependeDe) > 0 {
			cp.DependeDe = append([]string(nil), v.DependeDe...)
		}
		if len(v.ImpactaDiretamente) > 0 {
			cp.ImpactaDiretamente = append([]string(nil), v.ImpactaDiretamente...)
		}
		if len(v.ChecklistAuditoria) > 0 {
			cp.ChecklistAuditoria = append([]string(nil), v.ChecklistAuditoria...)
		}
		dst[k] = cp
	}
	return dst
}

func calcularAssinaturaGrafo(paths *config.Paths) string {
	if paths == nil {
		return ""
	}
	var partes []string
	addStat := func(p string) {
		if p == "" {
			return
		}
		if st, err := os.Stat(filepath.Clean(p)); err == nil {
			partes = append(partes, fmt.Sprintf("%s:%d:%d", p, st.ModTime().UnixNano(), st.Size()))
		} else {
			partes = append(partes, p+":missing")
		}
	}
	addDir := func(dir string) {
		if dir == "" {
			return
		}
		_ = filepath.Walk(filepath.Clean(dir), func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				if strings.HasPrefix(info.Name(), ".") {
					return filepath.SkipDir
				}
				partes = append(partes, fmt.Sprintf("d:%s:%d", p, info.ModTime().UnixNano()))
				return nil
			}
			partes = append(partes, fmt.Sprintf("f:%s:%d:%d", p, info.ModTime().UnixNano(), info.Size()))
			return nil
		})
	}
	addDir(paths.ADRsDir)
	addDir(paths.VaultDir)
	addDir(paths.EstadosDir)
	addStat(caminhoStoreFatos(paths))
	if paths.JambuCoreDir != "" {
		addStat(filepath.Join(paths.JambuCoreDir, "tasks", "todo.md"))
	}
	return strings.Join(partes, "|")
}

func garantirNo(g map[string]NoGrafo, id, tipo, caminho, descricao string) NoGrafo {
	no, ok := g[id]
	if !ok {
		no = NoGrafo{
			ID:        id,
			Tipo:      tipo,
			Caminho:   caminho,
			Descricao: descricao,
		}
		g[id] = no
	}
	return no
}

func conectarNos(g map[string]NoGrafo, origemID, destinoID string) {
	if origemID == "" || destinoID == "" || strings.EqualFold(origemID, destinoID) {
		return
	}
	if orig, ok := g[origemID]; ok {
		orig.DependeDe = appendUniqueString(orig.DependeDe, destinoID)
		g[origemID] = orig
	}
	if dest, ok := g[destinoID]; ok {
		dest.ImpactaDiretamente = appendUniqueString(dest.ImpactaDiretamente, origemID)
		g[destinoID] = dest
	}
}

func ingerirMarkdownNoGrafo(g map[string]NoGrafo, dir, tipoPadrao string) {
	cleanDir := filepath.Clean(dir)
	info, err := os.Stat(cleanDir)
	if err != nil || !info.IsDir() {
		return
	}

	_ = filepath.Walk(cleanDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".md") || strings.HasPrefix(info.Name(), "0000-") {
			return nil
		}

		nodeID := strings.TrimSuffix(info.Name(), ".md")
		// #nosec G304 G122 -- leitura restrita ao dir validado (ADRsDir/VaultDir)
		raw, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return nil
		}
		conteudo := string(raw)

		descricao := "Documento indexado automaticamente no grafo vivo."
		for _, linha := range strings.Split(conteudo, "\n") {
			l := strings.TrimSpace(linha)
			if strings.HasPrefix(l, "# ") {
				descricao = strings.TrimSpace(strings.TrimPrefix(l, "# "))
				break
			}
		}

		garantirNo(g, nodeID, tipoPadrao, filepath.Clean(path), descricao)

		matches := reWikilink.FindAllStringSubmatch(conteudo, -1)
		for _, m := range matches {
			if len(m) < 2 {
				continue
			}
			alvo := strings.TrimSpace(m[1])
			alvo = strings.TrimSuffix(filepath.Base(alvo), ".md")
			if alvo == "" || strings.EqualFold(alvo, nodeID) {
				continue
			}
			garantirNo(g, alvo, "Referência / Wikilink", "", "Nó descoberto automaticamente via [[wikilink]].")
			conectarNos(g, nodeID, alvo)
		}
		return nil
	})
}

func ingerirFatosNoGrafo(g map[string]NoGrafo, paths *config.Paths) {
	storePath := caminhoStoreFatos(paths)
	if storePath == "" {
		return
	}
	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return
	}
	for _, f := range st.Facts {
		if f.Status != fatoStatusActive {
			continue
		}
		subj := strings.TrimSpace(f.Subject)
		if subj != "" {
			garantirNo(g, subj, "Entidade / Fato Bi-Temporal", storePath, fmt.Sprintf("Entidade acompanhada em fatos ativos (ex: %s = %s).", f.Predicate, f.Object))
			no := g[subj]
			no.Descricao = fmt.Sprintf("Entidade com fato ativo no store bi-temporal (%s=%s).", f.Predicate, f.Object)
			g[subj] = no
		}
		if ag := strings.TrimSpace(f.SourceAgent); ag != "" {
			agID := "@" + strings.TrimPrefix(strings.ToLower(ag), "@")
			garantirNo(g, agID, "Agente / Origem", "agentes/memoria_fatos.json", "Agente ou canal que registra fatos/tarefas no ecossistema.")
			conectarNos(g, agID, subj)
		}
	}
}

func ingerirTarefasNoGrafo(g map[string]NoGrafo, todoPath string) {
	if todoPath == "" {
		return
	}
	f, err := os.Open(filepath.Clean(todoPath)) // #nosec G304 -- caminho controlado dentro de JambuCoreDir
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	var tarefaAtual string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		raw := sc.Text()
		trim := strings.TrimSpace(raw)

		if strings.HasPrefix(trim, "- [ ] ") {
			texto := strings.TrimSpace(strings.TrimPrefix(trim, "- [ ] "))
			id := ""
			if m := reTarefaID.FindStringSubmatch(texto); len(m) >= 2 {
				id = m[1]
			} else {
				continue
			}
			tarefaAtual = id
			garantirNo(g, id, "Tarefa Aberta", todoPath, texto)
			continue
		}

		if strings.HasPrefix(trim, "- [x] ") || strings.HasPrefix(trim, "## ") || strings.HasPrefix(trim, "---") {
			tarefaAtual = ""
			continue
		}

		if tarefaAtual == "" {
			continue
		}

		lower := strings.ToLower(trim)
		if strings.Contains(lower, "**projeto:**") {
			if idx := strings.Index(trim, "**Projeto:**"); idx >= 0 {
				proj := strings.TrimSpace(trim[idx+len("**Projeto:**"):])
				if proj != "" {
					projID := "projeto:" + strings.ToLower(strings.ReplaceAll(proj, " ", "-"))
					garantirNo(g, projID, "Projeto", todoPath, fmt.Sprintf("Projeto vinculado a tarefas abertas (%s).", proj))
					conectarNos(g, tarefaAtual, projID)
				}
			}
		}
		if strings.Contains(lower, "**responsável:**") || strings.Contains(lower, "**responsavel:**") {
			for _, m := range reResponsavel.FindAllStringSubmatch(trim, -1) {
				if len(m) >= 2 {
					agID := "@" + strings.ToLower(m[1])
					garantirNo(g, agID, "Agente / Responsável", todoPath, "Agente responsável por tarefas no ecossistema.")
					conectarNos(g, tarefaAtual, agID)
				}
			}
		}
	}
}

func ingerirEstadoTarefasNoGrafo(g map[string]NoGrafo, estadosDir string) {
	entries, err := os.ReadDir(filepath.Clean(estadosDir))
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		nome := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
		if nome == "" {
			continue
		}
		snapID := "snapshot:" + nome
		garantirNo(g, snapID, "Snapshot de Tarefa", filepath.Join(estadosDir, e.Name()), "Snapshot compacto de estado de tarefa para handoff entre agentes.")
		conectarNos(g, snapID, "estado_tarefas")
	}
}

func construirSementeGrafo(paths *config.Paths) map[string]NoGrafo {
	g := make(map[string]NoGrafo)
	backupScript := "backup_jambu_core.sh"
	memoriaPath := "agentes/memoria_lucy.md"
	estadosDir := "agentes/estado_tarefas"
	if paths != nil {
		if paths.BackupScript != "" {
			backupScript = paths.BackupScript
		}
		if paths.MemoriaPath != "" {
			memoriaPath = paths.MemoriaPath
		}
		if paths.EstadosDir != "" {
			estadosDir = paths.EstadosDir
		}
	}

	g["backup_jambu_core.sh"] = NoGrafo{
		ID:        "backup_jambu_core.sh",
		Tipo:      "Script de Sistema / Shell",
		Caminho:   backupScript,
		Descricao: "Script oficial de sincronização incremental para o Google Drive e Git auto-sync.",
		DependeDe: []string{
			"rclone (Google Drive remoto GD-Lucivaldo:jambu-core)",
			"git (Repositório local e GitHub origin/main)",
			"Variáveis de Ambiente: JAMBU_CORE_CONFIRM_DELETE e JAMBU_CORE_AUTO_COMMIT",
		},
		ImpactaDiretamente: []string{
			"crontab (Agendamento de domingo 23:00)",
			"jambu_core_executar_backup (Tool no MCP)",
			"Backups físicos no SSD Arquivos e SSD Externo",
			"Backup portátil no Pendrive .jambu-core",
		},
		ChecklistAuditoria: []string{
			"Garantir que a sintaxe seja válida com 'bash -n backup_jambu_core.sh'.",
			"Verificar se o crontab passa JAMBU_CORE_CONFIRM_DELETE=SIM e JAMBU_CORE_AUTO_COMMIT=1.",
			"Confirmar se 'jambu-mcp/internal/tools/backup.go' exporta as variáveis de ambiente corretas.",
			"Validar se credenciais (.env, *.key, rclone.conf) permanecem na lista SENSITIVE_EXCLUDES.",
		},
	}

	g["crontab"] = NoGrafo{
		ID:        "crontab",
		Tipo:      "Serviço Agendador do SO (Cron)",
		Caminho:   "/var/spool/cron/crontabs/lucivaldo-junior",
		Descricao: "Agendamento semanal recorrente para executar o backup às 23:00 de domingo.",
		DependeDe: []string{
			"backup_jambu_core.sh",
			"Ambiente Linux (env, bash, rclone)",
		},
		ImpactaDiretamente: []string{
			"Integridade periódica do repositório no Google Drive",
		},
		ChecklistAuditoria: []string{
			"Verificar 'crontab -l' para garantir que os caminhos absolutos estejam corretos.",
			"Confirmar que as variáveis JAMBU_CORE_CONFIRM_DELETE e JAMBU_CORE_AUTO_COMMIT estão definidas antes do comando.",
			"Validar redirecionamento de logs para não acumular processos travados.",
		},
	}

	g["paths.go"] = NoGrafo{
		ID:        "paths.go",
		Tipo:      "Configuração Canônica em Go",
		Caminho:   "jambu-mcp/internal/config/paths.go",
		Descricao: "Mapeamento central e canônico de todos os caminhos do ecossistema para o servidor MCP.",
		DependeDe: []string{
			"Diretório base do usuário ($HOME)",
			"Estrutura de diretórios de ~/Documentos/jambu-core",
		},
		ImpactaDiretamente: []string{
			"Todas as ferramentas do servidor jambu-mcp (memoria, relatorios, backup, estado_tarefa)",
			"Testes unitários 'paths_test.go' e 'tools_test.go'",
		},
		ChecklistAuditoria: []string{
			"Rodar 'go test ./internal/config/...' imediatamente após alterações.",
			"Garantir retrocompatibilidade com links de relatórios e memória.",
			"Recompilar o binário jambu-mcp se algum caminho mudar.",
		},
	}

	g["memoria_lucy.md"] = NoGrafo{
		ID:        "memoria_lucy.md",
		Tipo:      "Base de Conhecimento Viva / Markdown",
		Caminho:   memoriaPath,
		Descricao: "Fonte da verdade histórica contendo preferências, decisões técnicas, hardware e formações.",
		DependeDe: []string{
			"Registro contínuo do agente Lucy e interações do desenvolvedor",
		},
		ImpactaDiretamente: []string{
			"jambu_core_obter_memoria e jambu_core_buscar_memoria (MCP)",
			"Contexto de inicialização e diretrizes globais do agente Lucy",
			"Prompts do ecossistema e relatórios de acompanhamento",
		},
		ChecklistAuditoria: []string{
			"Nunca usar citações com '>' para evitar linhas laterais na tela.",
			"Preservar as convenções em dialeto paraense ('tu').",
			"Manter o histórico ordenado por data e preservar registros anteriores.",
		},
	}

	g["jambu-work"] = NoGrafo{
		ID:        "jambu-work",
		Tipo:      "Suíte Corporativa & Audit-Proof",
		Caminho:   "jambu-work",
		Descricao: "Ambiente corporativo leve, despersonalizado e seguro (BYOK) para estações de trabalho.",
		DependeDe: []string{
			"Variável de ambiente GEMINI_API_KEY em memória",
			"Scripts de inicialização rápida (lucy.sh, abrir_console.sh)",
		},
		ImpactaDiretamente: []string{
			"Pair programming e engenharia corporativa",
			"jambu-console (Dashboard Web local)",
		},
		ChecklistAuditoria: []string{
			"Garantir ausência total de credenciais ou histórico pessoal no repositório.",
			"Validar execução em terminais corporativos e WSL2.",
		},
	}

	g["jambu-console"] = NoGrafo{
		ID:        "jambu-console",
		Tipo:      "Servidor Web & Telemetria em Go",
		Caminho:   "jambu-console",
		Descricao: "Dashboard web local para monitoramento em tempo real do ecossistema e tarefas.",
		DependeDe: []string{
			"Go 1.22+",
			"Arquivo tasks/todo.md e tasks/lessons.md",
		},
		ImpactaDiretamente: []string{
			"Acesso web na porta local 8080",
			"Visualização de progresso e métricas de tarefas",
		},
		ChecklistAuditoria: []string{
			"Garantir compilação limpa com 'go build'.",
			"Validar portas e ausência de vazamento de credenciais.",
		},
	}

	g["estado_tarefas"] = NoGrafo{
		ID:        "estado_tarefas",
		Tipo:      "Armazenamento de Estado & Snapshots",
		Caminho:   estadosDir,
		Descricao: "Diretório de resumos compactos e snapshots históricos para transferências eficientes de tarefas.",
		DependeDe: []string{
			"jambu_core_salvar_estado_tarefa e jambu_core_obter_estado_tarefa (MCP)",
		},
		ImpactaDiretamente: []string{
			"Eficiência de contexto entre Lucy e os especialistas",
			"Métricas de retrabalho e reaberturas",
		},
		ChecklistAuditoria: []string{
			"Arquivos devem manter permissões 0600 em disco.",
			"Sanitizar strings para impedir qualquer inserção de API Keys ou senhas.",
		},
	}

	return g
}
