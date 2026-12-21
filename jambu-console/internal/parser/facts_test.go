package parser

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestListAndResolveFactConflicts(t *testing.T) {
	base := t.TempDir()
	agentes := filepath.Join(base, "agentes")
	if err := os.MkdirAll(agentes, 0750); err != nil {
		t.Fatalf("erro ao criar dir agentes: %v", err)
	}

	st := factsStore{
		NextSeq: 3,
		Facts: []BiTemporalFact{
			{ID: "F-0001", Subject: "evolution-go", Predicate: "versao", Object: "0.7.1", ValidFrom: "2026-10-01", RecordedAt: "2026-10-01T10:00:00Z", SourceAgent: "lucy", Status: FactStatusActive},
			{ID: "F-0002", Subject: "evolution-go", Predicate: "versao", Object: "0.7.2", ValidFrom: "2026-11-01", RecordedAt: "2026-11-01T10:00:00Z", SourceAgent: "whatsapp", Status: FactStatusPendingConflict, ConflictsID: "F-0001"},
		},
	}
	raw, _ := json.MarshalIndent(st, "", "  ")
	if err := os.WriteFile(filepath.Join(agentes, "memoria_fatos.json"), raw, 0600); err != nil {
		t.Fatalf("erro ao gravar store: %v", err)
	}

	conflicts, err := ListFactConflicts(base)
	if err != nil || len(conflicts) != 1 || conflicts[0].Candidate.ID != "F-0002" || conflicts[0].Active.ID != "F-0001" {
		t.Fatalf("conflitos inesperados: %+v (err=%v)", conflicts, err)
	}

	if _, err := ResolveFactConflict(base, "F-0002", "aprovar", "lucivaldo"); err != nil {
		t.Fatalf("erro ao aprovar: %v", err)
	}

	hist, err := ListFacts(base, "evolution-go", "versao", "2026-10-15", "")
	if err != nil || len(hist) != 1 || hist[0].Object != "0.7.1" {
		t.Fatalf("consulta histórica incorreta: %+v (err=%v)", hist, err)
	}

	ativos, err := ListFacts(base, "evolution-go", "versao", "", "active")
	if err != nil || len(ativos) != 1 || ativos[0].Object != "0.7.2" {
		t.Fatalf("consulta ativa incorreta: %+v (err=%v)", ativos, err)
	}
}
