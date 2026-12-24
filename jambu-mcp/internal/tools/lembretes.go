// Package tools implementa lembretes agendados locais persistidos em JSON atômico (zero LLM).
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

// Lembrete representa um lembrete agendado localmente pelo desenvolvedor ou agente.
type Lembrete struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
	DueAt     string `json:"due_at"` // RFC3339
	CreatedAt string `json:"created_at"`
	Status    string `json:"status"` // pending, done
}

type storeLembretes struct {
	NextSeq   int        `json:"next_seq"`
	Reminders []Lembrete `json:"reminders"`
}

var lembretesMu sync.Mutex

func caminhoStoreLembretes(paths *config.Paths) string {
	if paths == nil || paths.JambuCoreIADir == "" {
		return ""
	}
	return filepath.Clean(filepath.Join(paths.JambuCoreIADir, "lembretes.json"))
}

// RegistrarToolsLembretes adiciona agendamento, listagem e conclusão de lembretes no MCP Go.
func RegistrarToolsLembretes(s *server.MCPServer, paths *config.Paths) {
	toolAdd := mcp.NewTool("jambu_core_agendar_lembrete",
		mcp.WithDescription("Agenda um lembrete local em agentes/lembretes.json usando 'em_minutos' (ex: 30) ou 'quando' ('YYYY-MM-DD HH:MM')."),
		mcp.WithString("mensagem", mcp.Required(), mcp.Description("Texto curto do lembrete")),
		mcp.WithNumber("em_minutos", mcp.Description("Minutos a partir de agora (ex: 15, 60)")),
		mcp.WithString("quando", mcp.Description("Data/hora local no formato 'YYYY-MM-DD HH:MM'")),
	)
	s.AddTool(toolAdd, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreLembretes(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}
		msg, err := request.RequireString("mensagem")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'mensagem' é obrigatório."), nil
		}
		emMin := int(request.GetFloat("em_minutos", 0))
		quando := strings.TrimSpace(request.GetString("quando", ""))

		var due time.Time
		if emMin > 0 {
			due = time.Now().Add(time.Duration(emMin) * time.Minute)
		} else if quando != "" {
			due, err = time.ParseInLocation("2006-01-02 15:04", quando, time.Local)
			if err != nil {
				return mcp.NewToolResultError("formato inválido em 'quando': use 'YYYY-MM-DD HH:MM'"), nil
			}
		} else {
			return mcp.NewToolResultError("informe 'em_minutos' (> 0) ou 'quando' ('YYYY-MM-DD HH:MM')"), nil
		}

		lem, err := agendarLembreteNoStore(storePath, msg, due)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(fmt.Sprintf("Lembrete `%s` agendado para `%s`: %s", lem.ID, due.Format("2006-01-02 15:04"), lem.Message)), nil
	})

	toolList := mcp.NewTool("jambu_core_listar_lembretes",
		mcp.WithDescription("Lista lembretes pendentes (ou vencidos) do Jambu Core."),
	)
	s.AddTool(toolList, func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreLembretes(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}
		saida, err := listarLembretesNoStore(storePath, time.Now())
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(saida), nil
	})

	toolDone := mcp.NewTool("jambu_core_concluir_lembrete",
		mcp.WithDescription("Marca um lembrete pendente como concluído."),
		mcp.WithString("id", mcp.Required(), mcp.Description("ID do lembrete (ex: 'L-0001')")),
	)
	s.AddTool(toolDone, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		storePath := caminhoStoreLembretes(paths)
		if storePath == "" {
			return mcp.NewToolResultError("Diretório de memória do Jambu Core não configurado."), nil
		}
		id, err := request.RequireString("id")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'id' é obrigatório."), nil
		}
		msg, err := concluirLembreteNoStore(storePath, id)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(msg), nil
	})
}

func carregarStoreLembretes(path string) (*storeLembretes, error) {
	// #nosec G304 -- caminho controlado por config.Paths
	dados, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		if os.IsNotExist(err) {
			return &storeLembretes{NextSeq: 1, Reminders: []Lembrete{}}, nil
		}
		return nil, err
	}
	var st storeLembretes
	if err := json.Unmarshal(dados, &st); err != nil {
		return nil, err
	}
	if st.NextSeq <= 0 {
		st.NextSeq = len(st.Reminders) + 1
	}
	return &st, nil
}

func salvarStoreLembretes(path string, st *storeLembretes) error {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return err
	}
	dados, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, dados, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func agendarLembreteNoStore(path, mensagem string, due time.Time) (Lembrete, error) {
	msg, err := validarCampoFato("mensagem", mensagem, 300)
	if err != nil {
		return Lembrete{}, err
	}
	lembretesMu.Lock()
	defer lembretesMu.Unlock()

	st, err := carregarStoreLembretes(path)
	if err != nil {
		return Lembrete{}, err
	}
	lem := Lembrete{
		ID:        fmt.Sprintf("L-%04d", st.NextSeq),
		Message:   msg,
		DueAt:     due.UTC().Format(time.RFC3339),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Status:    "pending",
	}
	st.NextSeq++
	st.Reminders = append(st.Reminders, lem)
	if err := salvarStoreLembretes(path, st); err != nil {
		return Lembrete{}, err
	}
	return lem, nil
}

func listarLembretesNoStore(path string, agora time.Time) (string, error) {
	lembretesMu.Lock()
	defer lembretesMu.Unlock()

	st, err := carregarStoreLembretes(path)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	count := 0
	for _, r := range st.Reminders {
		if r.Status != "pending" {
			continue
		}
		count++
		tag := "agendado"
		if dt, err := time.Parse(time.RFC3339, r.DueAt); err == nil {
			if !dt.After(agora) {
				tag = "VENCIDO"
			}
			sb.WriteString(fmt.Sprintf("- `%s` [%s] **%s** — %s\n", r.ID, tag, dt.Local().Format("2006-01-02 15:04"), r.Message))
		} else {
			sb.WriteString(fmt.Sprintf("- `%s` [%s] %s\n", r.ID, tag, r.Message))
		}
	}
	if count == 0 {
		return "Nenhum lembrete pendente.", nil
	}
	return fmt.Sprintf("### Lembretes Pendentes (%d)\n\n%s", count, strings.TrimSpace(sb.String())), nil
}

func concluirLembreteNoStore(path, id string) (string, error) {
	lembretesMu.Lock()
	defer lembretesMu.Unlock()

	st, err := carregarStoreLembretes(path)
	if err != nil {
		return "", err
	}
	for i := range st.Reminders {
		if strings.EqualFold(st.Reminders[i].ID, strings.TrimSpace(id)) {
			st.Reminders[i].Status = "done"
			if err := salvarStoreLembretes(path, st); err != nil {
				return "", err
			}
			return fmt.Sprintf("Lembrete `%s` marcado como concluído.", st.Reminders[i].ID), nil
		}
	}
	return "", fmt.Errorf("lembrete '%s' não encontrado", id)
}
