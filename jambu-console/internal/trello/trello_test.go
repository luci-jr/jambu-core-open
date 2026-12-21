package trello

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncProjectWithConfig(t *testing.T) {
	tmpDir := t.TempDir()
	tasksDir := filepath.Join(tmpDir, "tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		t.Fatal(err)
	}

	todoContent := `# Jambu Core Tasks
## 📌 Backlog Prioritário
- [ ] **[MESA-CHEF-TEST1] Tarefa Nova**
  - **Projeto:** MesaChef
  - **Contexto:** Descricao teste
  - **Responsável:** @backend

## ✅ Concluídas Recentemente
- [x] **[MESA-CHEF-DONE1] Tarefa Feita**
  - **Projeto:** MesaChef
`
	if err := os.WriteFile(filepath.Join(tasksDir, "todo.md"), []byte(todoContent), 0644); err != nil {
		t.Fatal(err)
	}

	var createdCalls, updatedCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/boards/board123"):
			_ = json.NewEncoder(w).Encode(trelloBoard{ID: "board123", Name: "Mesa Chef", ShortURL: "https://trello.com/b/test"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/lists"):
			_ = json.NewEncoder(w).Encode([]trelloList{
				{ID: "list-backlog", Name: "Backlog"},
				{ID: "list-done", Name: "Concluído 🎉"},
			})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/labels"):
			_ = json.NewEncoder(w).Encode([]trelloLabel{})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/labels"):
			_ = json.NewEncoder(w).Encode(trelloLabel{ID: "lbl-1", Name: "MesaChef", Color: "orange"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/cards"):
			_ = json.NewEncoder(w).Encode([]trelloCard{
				{ID: "card-done-1", Name: "[MESA-CHEF-DONE1] Tarefa Feita", Desc: "antiga", IDList: "list-backlog"},
			})
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/cards"):
			createdCalls++
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "new-card"})
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/cards/card-done-1"):
			updatedCalls++
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "card-done-1"})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg := Config{
		APIKey:  "key",
		Token:   "tok",
		BoardID: "board123",
		BaseURL: srv.URL,
	}

	res, err := SyncProjectWithConfig(tmpDir, "MesaChef", cfg)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if res.Created != 1 || createdCalls != 2 {
		t.Fatalf("esperado Created=1 e createdCalls=2, obtido Created=%d createdCalls=%d", res.Created, createdCalls)
	}
	if res.Updated != 1 || updatedCalls != 1 {
		t.Fatalf("esperado Updated=1, obtido %d", res.Updated)
	}
}
