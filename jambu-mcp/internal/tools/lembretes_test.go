package tools

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAgendarListarEConcluirLembrete(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "lembretes.json")
	agora := time.Now()

	l1, err := agendarLembreteNoStore(storePath, "Revisar PR MesaChef", agora.Add(20*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	l2, err := agendarLembreteNoStore(storePath, "Enviar fatura", agora.Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}

	lista, err := listarLembretesNoStore(storePath, agora)
	if err != nil || !strings.Contains(lista, l1.ID) || !strings.Contains(lista, "VENCIDO") {
		t.Fatalf("lista inesperada: %s (err=%v)", lista, err)
	}

	if _, err := concluirLembreteNoStore(storePath, l2.ID); err != nil {
		t.Fatal(err)
	}
	lista2, err := listarLembretesNoStore(storePath, agora)
	if err != nil || strings.Contains(lista2, l2.ID) || !strings.Contains(lista2, l1.ID) {
		t.Fatalf("esperava apenas %s pendente: %s (err=%v)", l1.ID, lista2, err)
	}
}
