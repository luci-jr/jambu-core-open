// Package tools implementa histórico (history), desfazer (undo) e resolução (resolve) para fatos e tarefas (ADR 0012).
package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegistrarToolsFatosLifecycle adiciona as tools jambu_core_historico_fato, jambu_core_desfazer_fato e jambu_core_resolver_item.
func RegistrarToolsFatosLifecycle(s *server.MCPServer, paths *config.Paths) {
	toolHist := mcp.NewTool("jambu_core_historico_fato",
		mcp.WithDescription("Lista o histórico auditável de mudanças (created, conflict_approved, conflict_rejected, refreshed, undo) de um fato bi-temporal."),
		mcp.WithString("id", mcp.Required(), mcp.Description("ID do fato (ex: 'F-0001')")),
	)
	s.AddTool(toolHist, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreFatos(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}
		id, err := request.RequireString("id")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'id' é obrigatório."), nil
		}
		saida, err := obterHistoricoFato(storePath, id)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(saida), nil
	})

	toolUndo := mcp.NewTool("jambu_core_desfazer_fato",
		mcp.WithDescription("Desfaz a última transição de estado (resolução de conflito ou refresh de fato stale) registrada no histórico do fato."),
		mcp.WithString("id", mcp.Required(), mcp.Description("ID do fato a reverter (ex: 'F-0002')")),
		mcp.WithString("actor", mcp.Description("Quem executou o undo (padrão: 'humano')")),
	)
	s.AddTool(toolUndo, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreFatos(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}
		id, err := request.RequireString("id")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'id' é obrigatório."), nil
		}
		actor := strings.TrimSpace(request.GetString("actor", "humano"))
		msg, err := desfazerUltimaTransicaoFato(storePath, id, actor)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(msg), nil
	})

	toolResolve := mcp.NewTool("jambu_core_resolver_item",
		mcp.WithDescription("Encerra uma tarefa aberta em tasks/todo.md ('- [ ]' -> '- [x]') ou confirma revisão de um fato ativo stale (renova recorded_at com evento no histórico)."),
		mcp.WithString("tipo", mcp.Required(), mcp.Description("Tipo do item: 'tarefa' ou 'fato'")),
		mcp.WithString("id", mcp.Required(), mcp.Description("ID da tarefa (ex: 'MESA-CHEF-HARDWARE-REAL') ou ID do fato (ex: 'F-0001')")),
		mcp.WithString("actor", mcp.Description("Quem resolveu/revisou (padrão: 'humano')")),
	)
	s.AddTool(toolResolve, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tipo, err := request.RequireString("tipo")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'tipo' é obrigatório ('tarefa' ou 'fato')."), nil
		}
		id, err := request.RequireString("id")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'id' é obrigatório."), nil
		}
		actor := strings.TrimSpace(request.GetString("actor", "humano"))
		if actor == "" {
			actor = "humano"
		}

		switch strings.ToLower(strings.TrimSpace(tipo)) {
		case "tarefa", "task":
			if paths == nil || paths.JambuCoreDir == "" {
				return mcp.NewToolResultError("Diretório raiz do Jambu Core não configurado."), nil
			}
			todoPath := filepath.Join(paths.JambuCoreDir, "tasks", "todo.md")
			msg, err := concluirTarefaNoTodo(todoPath, id)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(msg), nil
		case "fato", "fact":
			storePath := caminhoStoreFatos(paths)
			if storePath == "" {
				return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
			}
			msg, err := renovarFatoStale(storePath, id, actor)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(msg), nil
		default:
			return mcp.NewToolResultError(fmt.Sprintf("tipo inválido '%s': use 'tarefa' ou 'fato'", tipo)), nil
		}
	})
}

func obterHistoricoFato(storePath, id string) (string, error) {
	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return "", err
	}
	for _, f := range st.Facts {
		if strings.EqualFold(f.ID, strings.TrimSpace(id)) {
			var sb strings.Builder
			sb.WriteString(fmt.Sprintf("### Histórico do Fato `%s` (%s, %s = %s)\n", f.ID, f.Subject, f.Predicate, f.Object))
			sb.WriteString(fmt.Sprintf("- **Status atual:** `%s` | **recorded_at:** `%s`\n", f.Status, f.RecordedAt))
			if len(f.History) == 0 {
				sb.WriteString("- Nenhum evento de transição registrado após a criação.\n")
				return strings.TrimSpace(sb.String()), nil
			}
			for i, ev := range f.History {
				sb.WriteString(fmt.Sprintf("%d. `%s` — **%s** por `%s`", i+1, ev.At, ev.Action, ev.Actor))
				if ev.PrevStatus != "" && ev.NewStatus != "" {
					sb.WriteString(fmt.Sprintf(" (`%s` → `%s`)", ev.PrevStatus, ev.NewStatus))
				}
				sb.WriteString("\n")
			}
			return strings.TrimSpace(sb.String()), nil
		}
	}
	return "", fmt.Errorf("fato '%s' não encontrado", id)
}

func desfazerUltimaTransicaoFato(storePath, id, actor string) (string, error) {
	if strings.TrimSpace(actor) == "" {
		actor = "humano"
	}

	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return "", err
	}

	idx := -1
	for i := range st.Facts {
		if strings.EqualFold(st.Facts[i].ID, strings.TrimSpace(id)) {
			idx = i
			break
		}
	}
	if idx == -1 {
		return "", fmt.Errorf("fato '%s' não encontrado", id)
	}
	f := &st.Facts[idx]
	if len(f.History) == 0 {
		return "", fmt.Errorf("fato '%s' não possui transições reversíveis no histórico", f.ID)
	}

	ultimo := f.History[len(f.History)-1]
	if ultimo.Action == "undo" {
		return "", fmt.Errorf("a última ação em '%s' já foi um undo", f.ID)
	}

	agora := time.Now().UTC().Format(time.RFC3339)
	statusAntes := f.Status

	switch ultimo.Action {
	case "conflict_rejected":
		f.Status = ultimo.PrevStatus
		f.ResolvedAt = ""
		f.ResolvedBy = ""
	case "conflict_approved":
		f.Status = ultimo.PrevStatus
		f.ValidTo = ultimo.PrevValTo
		f.ResolvedAt = ""
		f.ResolvedBy = ""
		// Se desfez a aprovação de um candidato, restaura o fato anterior desafiado
		if f.ConflictsID != "" {
			for j := range st.Facts {
				if st.Facts[j].ID == f.ConflictsID && st.Facts[j].Status == fatoStatusSuperseded && len(st.Facts[j].History) > 0 {
					prev := st.Facts[j].History[len(st.Facts[j].History)-1]
					if prev.Action == "conflict_approved" {
						st.Facts[j].Status = prev.PrevStatus
						st.Facts[j].ValidTo = prev.PrevValTo
						st.Facts[j].ResolvedAt = ""
						st.Facts[j].ResolvedBy = ""
						st.Facts[j].History = append(st.Facts[j].History, FatoEvento{
							At:         agora,
							Action:     "undo",
							Actor:      actor,
							PrevStatus: fatoStatusSuperseded,
							NewStatus:  st.Facts[j].Status,
						})
					}
					break
				}
			}
		}
	case "refreshed":
		if ultimo.PrevRecAt != "" {
			f.RecordedAt = ultimo.PrevRecAt
		}
	default:
		return "", fmt.Errorf("ação '%s' em '%s' não é reversível automaticamente", ultimo.Action, f.ID)
	}

	f.History = append(f.History, FatoEvento{
		At:         agora,
		Action:     "undo",
		Actor:      actor,
		PrevStatus: statusAntes,
		NewStatus:  f.Status,
	})

	if err := salvarStoreFatos(storePath, st); err != nil {
		return "", err
	}
	return fmt.Sprintf("Undo aplicado em `%s` por %s (ação revertida: `%s`; status atual: `%s`).", f.ID, actor, ultimo.Action, f.Status), nil
}

func renovarFatoStale(storePath, id, actor string) (string, error) {
	fatosWriteMu.Lock()
	defer fatosWriteMu.Unlock()

	st, err := carregarStoreFatos(storePath)
	if err != nil {
		return "", err
	}
	for i := range st.Facts {
		if strings.EqualFold(st.Facts[i].ID, strings.TrimSpace(id)) {
			f := &st.Facts[i]
			if f.Status != fatoStatusActive {
				return "", fmt.Errorf("apenas fatos ativos podem ser revisados (status atual de %s: %s)", f.ID, f.Status)
			}
			agora := time.Now().UTC().Format(time.RFC3339)
			prevRec := f.RecordedAt
			f.RecordedAt = agora
			f.History = append(f.History, FatoEvento{
				At:        agora,
				Action:    "refreshed",
				Actor:     actor,
				PrevRecAt: prevRec,
			})
			if err := salvarStoreFatos(storePath, st); err != nil {
				return "", err
			}
			return fmt.Sprintf("Fato `%s` marcado como revisado por %s (recorded_at atualizado para `%s`).", f.ID, actor, agora), nil
		}
	}
	return "", fmt.Errorf("fato '%s' não encontrado", id)
}

func concluirTarefaNoTodo(todoPath, id string) (string, error) {
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return "", fmt.Errorf("ID da tarefa não pode ser vazio")
	}
	cleanPath := filepath.Clean(todoPath)
	// #nosec G304 -- caminho controlado dentro de JambuCoreDir
	raw, err := os.ReadFile(cleanPath)
	if err != nil {
		return "", fmt.Errorf("erro ao ler todo.md: %w", err)
	}
	linhas := strings.Split(string(raw), "\n")
	alvo := "[" + strings.ToUpper(cleanID) + "]"
	encontrada := false
	for i, linha := range linhas {
		trim := strings.TrimSpace(linha)
		if strings.HasPrefix(trim, "- [ ] ") && strings.Contains(strings.ToUpper(trim), alvo) {
			linhas[i] = strings.Replace(linha, "- [ ] ", "- [x] ", 1)
			encontrada = true
			break
		}
	}
	if !encontrada {
		return "", fmt.Errorf("tarefa aberta '%s' não encontrada em tasks/todo.md", cleanID)
	}
	// #nosec G306 G703 -- escrita segura restrita ao todo.md controlado por config.Paths com permissao 0600
	if err := os.WriteFile(cleanPath, []byte(strings.Join(linhas, "\n")), 0600); err != nil {
		return "", fmt.Errorf("erro ao atualizar todo.md: %w", err)
	}
	return fmt.Sprintf("Tarefa `%s` marcada como concluída (`- [x]`) em `tasks/todo.md`.", cleanID), nil
}
