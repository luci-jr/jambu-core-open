package tools

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistrarFatoEConflitoHumano(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "memoria_fatos.json")

	// 1. Primeiro fato entra como active
	f1, conflito, err := registrarFatoNoStore(storePath, "evolution-go", "versao", "0.7.1", "2026-10-01", "lucy", "stack inicial")
	if err != nil {
		t.Fatalf("erro inesperado ao registrar fato 1: %v", err)
	}
	if conflito || f1.Status != fatoStatusActive {
		t.Fatalf("esperava fato ativo sem conflito, obteve status=%s conflito=%v", f1.Status, conflito)
	}

	// 2. Mesmo valor é idempotente
	fDup, conflito, err := registrarFatoNoStore(storePath, "evolution-go", "versao", "0.7.1", "2026-10-02", "subagente", "")
	if err != nil || conflito || fDup.ID != f1.ID {
		t.Fatalf("esperava idempotência retornando %s, obteve id=%s conflito=%v err=%v", f1.ID, fDup.ID, conflito, err)
	}

	// 3. Valor divergente abre pending_conflict sem sobrescrever f1
	f2, conflito, err := registrarFatoNoStore(storePath, "evolution-go", "versao", "0.7.2", "2026-11-01", "whatsapp", "upgrade no swarm")
	if err != nil {
		t.Fatalf("erro inesperado ao registrar conflito: %v", err)
	}
	if !conflito || f2.Status != fatoStatusPendingConflict || f2.ConflictsID != f1.ID {
		t.Fatalf("esperava pending_conflict sobre %s, obteve %+v", f1.ID, f2)
	}

	// 4. Fila de conflitos lista f2
	lista, err := listarConflitosNoStore(storePath)
	if err != nil || !strings.Contains(lista, f2.ID) || !strings.Contains(lista, "0.7.1") || !strings.Contains(lista, "0.7.2") {
		t.Fatalf("fila de conflitos inesperada: %s (err=%v)", lista, err)
	}

	// 5. Aprovação humana encerra f1 com valid_to e ativa f2
	if _, err := resolverConflitoNoStore(storePath, f2.ID, "aprovar", "lucivaldo"); err != nil {
		t.Fatalf("erro ao aprovar conflito: %v", err)
	}

	// 6. Consulta histórica as_of=2026-10-15 deve devolver 0.7.1
	hist, err := consultarFatosNoStore(storePath, "evolution-go", "versao", "2026-10-15", "")
	if err != nil || !strings.Contains(hist, "0.7.1") || strings.Contains(hist, "0.7.2") {
		t.Fatalf("consulta histórica incorreta: %s (err=%v)", hist, err)
	}

	// 7. Consulta atual deve devolver apenas 0.7.2
	atual, err := consultarFatosNoStore(storePath, "evolution-go", "versao", "", "active")
	if err != nil || !strings.Contains(atual, "0.7.2") || strings.Contains(atual, "0.7.1") {
		t.Fatalf("consulta atual incorreta: %s (err=%v)", atual, err)
	}
}

func TestRejeitarConflitoMantemFatoAtivo(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "memoria_fatos.json")

	f1, _, err := registrarFatoNoStore(storePath, "jambu-mcp", "linguagem", "Go", "2026-10-01", "lucy", "")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	f2, conflito, err := registrarFatoNoStore(storePath, "jambu-mcp", "linguagem", "Python", "2026-12-01", "agente-x", "")
	if err != nil || !conflito {
		t.Fatalf("esperava conflito, obteve conflito=%v err=%v", conflito, err)
	}

	if _, err := resolverConflitoNoStore(storePath, f2.ID, "rejeitar", "lucivaldo"); err != nil {
		t.Fatalf("erro ao rejeitar conflito: %v", err)
	}

	atual, err := consultarFatosNoStore(storePath, "jambu-mcp", "linguagem", "", "active")
	if err != nil || !strings.Contains(atual, f1.ID) || strings.Contains(atual, "Python") {
		t.Fatalf("esperava manter %s ativo após rejeição: %s (err=%v)", f1.ID, atual, err)
	}
}

func TestRegistrarFatoBloqueiaSegredo(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "memoria_fatos.json")
	_, _, err := registrarFatoNoStore(storePath, "aws", "token", "ghp_1234567890abcdefghijklmnopqrstuvwx", "2026-12-01", "lucy", "")
	if err == nil {
		t.Fatal("esperava bloqueio de credencial/token no fato")
	}
}
