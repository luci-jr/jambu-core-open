// Package tools expõe helpers exportados de Brief diário e Digest semanal (ADR 0012).
package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
)

// GerarBrief gera o resumo de bordo diário determinístico (zero LLM).
func GerarBrief(paths *config.Paths, agora time.Time) string {
	return gerarBriefJambu(paths, agora, briefDefaultStaleDias, briefDefaultMaxTarefas, briefDefaultMaxADRs)
}

// GerarDigest gera o digest semanal consolidando conflitos, tarefas abertas, fatos recentes/stale e ADRs da janela.
func GerarDigest(paths *config.Paths, agora time.Time, dias int) string {
	if dias < 1 {
		dias = 7
	}
	corte := agora.AddDate(0, 0, -dias)
	limiteStale := agora.AddDate(0, 0, -briefDefaultStaleDias)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Digest Semanal — Jambu Core (%s → %s)\n\n", corte.Format("2006-01-02"), agora.Format("2006-01-02")))

	if paths == nil {
		sb.WriteString("Caminhos do Jambu Core não configurados.\n")
		return sb.String()
	}

	// 1. Fatos novos na semana, conflitos pendentes e stale
	var novosSemana []Fato
	var conflitos []Fato
	var stale []Fato
	totalAtivos := 0

	if storePath := caminhoStoreFatos(paths); storePath != "" {
		if st, err := carregarStoreFatos(storePath); err == nil {
			for _, f := range st.Facts {
				switch f.Status {
				case fatoStatusPendingConflict:
					conflitos = append(conflitos, f)
				case fatoStatusActive:
					totalAtivos++
					if dt, ok := dataReferenciaFato(f); ok {
						if !dt.Before(corte) {
							novosSemana = append(novosSemana, f)
						}
						if dt.Before(limiteStale) {
							stale = append(stale, f)
						}
					}
				}
			}
		}
	}

	sb.WriteString("## 1. Panorama de Fatos Bi-Temporais\n")
	sb.WriteString(fmt.Sprintf("- **Ativos:** %d | **Novos/revisados (%dd):** %d | **Conflitos pendentes:** %d | **Stale (>%dd):** %d\n",
		totalAtivos, dias, len(novosSemana), len(conflitos), briefDefaultStaleDias, len(stale)))
	if len(novosSemana) > 0 {
		sb.WriteString("\n### Destaques da Semana\n")
		maxShow := len(novosSemana)
		if maxShow > 15 {
			maxShow = 15
		}
		for _, f := range novosSemana[:maxShow] {
			sb.WriteString(fmt.Sprintf("- `%s` (%s.%s) = `%s` [origem: `%s`]\n", f.ID, f.Subject, f.Predicate, f.Object, f.SourceAgent))
		}
	}

	// 2. Tarefas abertas
	todoPath := ""
	if paths.JambuCoreDir != "" {
		todoPath = filepath.Join(paths.JambuCoreDir, "tasks", "todo.md")
	}
	tarefas := extrairTarefasAbertas(todoPath, 20)
	sb.WriteString(fmt.Sprintf("\n## 2. Tarefas Abertas (%d)\n", len(tarefas)))
	if len(tarefas) == 0 {
		sb.WriteString("- Nenhuma tarefa aberta em `tasks/todo.md`.\n")
	} else {
		for _, t := range tarefas {
			sb.WriteString("- " + t + "\n")
		}
	}

	// 3. ADRs modificados/criados na janela
	var adrsRecentes []string
	if paths.ADRsDir != "" {
		if entries, err := os.ReadDir(filepath.Clean(paths.ADRsDir)); err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") || strings.HasPrefix(e.Name(), "0000-") {
					continue
				}
				info, err := e.Info()
				if err != nil {
					continue
				}
				if !info.ModTime().Before(corte) {
					adrsRecentes = append(adrsRecentes, fmt.Sprintf("`%s` (modificado em %s)", e.Name(), info.ModTime().Format("2006-01-02")))
				}
			}
			sort.Sort(sort.Reverse(sort.StringSlice(adrsRecentes)))
		}
	}
	sb.WriteString(fmt.Sprintf("\n## 3. ADRs Atualizados na Semana (%d)\n", len(adrsRecentes)))
	if len(adrsRecentes) == 0 {
		sb.WriteString("- Nenhum ADR criado ou modificado nos últimos 7 dias.\n")
	} else {
		for _, a := range adrsRecentes {
			sb.WriteString("- " + a + "\n")
		}
	}

	// 4. Conflitos pendentes para revisão humana
	sb.WriteString(fmt.Sprintf("\n## 4. Conflitos Aguardando Aprovação (%d)\n", len(conflitos)))
	if len(conflitos) == 0 {
		sb.WriteString("- Fila zerada.\n")
	} else {
		for _, c := range conflitos {
			sb.WriteString(fmt.Sprintf("- `%s` (%s.%s) = `%s` [desafia `%s`]\n", c.ID, c.Subject, c.Predicate, c.Object, c.ConflictsID))
		}
	}

	return strings.TrimSpace(sb.String()) + "\n"
}
