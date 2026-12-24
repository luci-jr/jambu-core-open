package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFatosHistoryUndoEResolve(t *testing.T) {
	tmp := t.TempDir()
	storePath := filepath.Join(tmp, "memoria_fatos.json")

	// 1. Cria fato ativo e conflito
	f1, _, err := registrarFatoNoStore(storePath, "evolution-go", "versao", "0.7.1", "2026-09-01", "lucy", "inicial")
	if err != nil {
		t.Fatal(err)
	}
	f2, conflito, err := registrarFatoNoStore(storePath, "evolution-go", "versao", "0.7.2", "2026-12-20", "sysops", "upgrade")
	if err != nil || !conflito {
		t.Fatalf("esperava conflito: %v %v", conflito, err)
	}

	// 2. Aprova conflito e valida histórico
	if _, err := resolverConflitoNoStore(storePath, f2.ID, "aprovar", "lucivaldo"); err != nil {
		t.Fatal(err)
	}
	hist, err := obterHistoricoFato(storePath, f2.ID)
	if err != nil || !strings.Contains(hist, "conflict_approved") {
		t.Fatalf("histórico inesperado: %s (err=%v)", hist, err)
	}

	// 3. Undo reverte aprovação e restaura f1 como active
	if _, err := desfazerUltimaTransicaoFato(storePath, f2.ID, "lucivaldo"); err != nil {
		t.Fatal(err)
	}
	ativo, err := consultarFatosNoStore(storePath, "evolution-go", "versao", "", "active")
	if err != nil || !strings.Contains(ativo, f1.ID) || strings.Contains(ativo, f2.ID) {
		t.Fatalf("esperava %s restaurado após undo: %s (err=%v)", f1.ID, ativo, err)
	}

	// 4. Refresh de fato stale + conclusão de tarefa
	if _, err := renovarFatoStale(storePath, f1.ID, "lucivaldo"); err != nil {
		t.Fatal(err)
	}
	histF1, err := obterHistoricoFato(storePath, f1.ID)
	if err != nil || !strings.Contains(histF1, "refreshed") {
		t.Fatalf("esperava refreshed no histórico de %s: %s (err=%v)", f1.ID, histF1, err)
	}

	todoPath := filepath.Join(tmp, "todo.md")
	if err := os.WriteFile(todoPath, []byte("- [ ] **[JAMBU-99] Testar resolve**\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := concluirTarefaNoTodo(todoPath, "JAMBU-99"); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(todoPath)
	if !strings.Contains(string(raw), "- [x] **[JAMBU-99]") {
		t.Fatalf("tarefa não foi marcada como concluída: %s", string(raw))
	}
}
