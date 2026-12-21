package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	FactStatusActive          = "active"
	FactStatusSuperseded      = "superseded"
	FactStatusPendingConflict = "pending_conflict"
	FactStatusRejected        = "rejected"
)

// BiTemporalFact espelha o schema de agentes/memoria_fatos.json definido no ADR 0011.
type BiTemporalFact struct {
	ID          string `json:"id"`
	Subject     string `json:"subject"`
	Predicate   string `json:"predicate"`
	Object      string `json:"object"`
	ValidFrom   string `json:"valid_from"`
	ValidTo     string `json:"valid_to,omitempty"`
	RecordedAt  string `json:"recorded_at"`
	SourceAgent string `json:"source_agent"`
	Evidence    string `json:"evidence,omitempty"`
	Status      string `json:"status"`
	ConflictsID string `json:"conflicts_id,omitempty"`
	ResolvedAt  string `json:"resolved_at,omitempty"`
	ResolvedBy  string `json:"resolved_by,omitempty"`
}

// FactConflict representa um conflito pendente junto do fato ativo desafiado.
type FactConflict struct {
	Candidate BiTemporalFact `json:"candidate"`
	Active    BiTemporalFact `json:"active"`
}

type factsStore struct {
	NextSeq int              `json:"next_seq"`
	Facts   []BiTemporalFact `json:"facts"`
}

var factsMu sync.Mutex

func factsFilePath(jambuDir string) string {
	return filepath.Clean(filepath.Join(jambuDir, "agentes", "memoria_fatos.json"))
}

func loadFactsStore(path string) (*factsStore, error) {
	dados, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &factsStore{NextSeq: 1, Facts: []BiTemporalFact{}}, nil
		}
		return nil, err
	}
	var st factsStore
	if err := json.Unmarshal(dados, &st); err != nil {
		return nil, err
	}
	if st.NextSeq <= 0 {
		st.NextSeq = len(st.Facts) + 1
	}
	return &st, nil
}

func saveFactsStore(path string, st *factsStore) error {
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

// ListFacts lista fatos bi-temporais filtrando opcionalmente por subject, predicate, asOf e status.
func ListFacts(jambuDir, subject, predicate, asOf, status string) ([]BiTemporalFact, error) {
	asOf = strings.TrimSpace(asOf)
	if asOf != "" {
		if _, err := time.Parse("2006-01-02", asOf); err != nil {
			return nil, fmt.Errorf("as_of inválido '%s': use YYYY-MM-DD", asOf)
		}
	}

	factsMu.Lock()
	defer factsMu.Unlock()

	st, err := loadFactsStore(factsFilePath(jambuDir))
	if err != nil {
		return nil, err
	}

	subj := strings.ToLower(strings.TrimSpace(subject))
	pred := strings.ToLower(strings.TrimSpace(predicate))
	stat := strings.ToLower(strings.TrimSpace(status))
	if stat == "" && asOf == "" {
		stat = FactStatusActive
	}

	out := []BiTemporalFact{}
	for _, f := range st.Facts {
		if subj != "" && !strings.Contains(strings.ToLower(f.Subject), subj) {
			continue
		}
		if pred != "" && !strings.Contains(strings.ToLower(f.Predicate), pred) {
			continue
		}
		if asOf != "" {
			if f.Status != FactStatusActive && f.Status != FactStatusSuperseded {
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
		out = append(out, f)
	}
	return out, nil
}

// ListFactConflicts retorna os candidatos em pending_conflict acompanhados do fato ativo desafiado.
func ListFactConflicts(jambuDir string) ([]FactConflict, error) {
	factsMu.Lock()
	defer factsMu.Unlock()

	st, err := loadFactsStore(factsFilePath(jambuDir))
	if err != nil {
		return nil, err
	}

	porID := make(map[string]BiTemporalFact, len(st.Facts))
	for _, f := range st.Facts {
		porID[f.ID] = f
	}

	conflicts := []FactConflict{}
	for _, f := range st.Facts {
		if f.Status == FactStatusPendingConflict {
			conflicts = append(conflicts, FactConflict{
				Candidate: f,
				Active:    porID[f.ConflictsID],
			})
		}
	}
	return conflicts, nil
}

// ResolveFactConflict aplica a decisão humana ('aprovar' ou 'rejeitar') a um conflito pendente.
func ResolveFactConflict(jambuDir, id, action, resolvedBy string) (string, error) {
	id = strings.TrimSpace(id)
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "aprovar" && action != "rejeitar" {
		return "", fmt.Errorf("ação inválida '%s': use 'aprovar' ou 'rejeitar'", action)
	}
	if strings.TrimSpace(resolvedBy) == "" {
		resolvedBy = "admin"
	}

	factsMu.Lock()
	defer factsMu.Unlock()

	path := factsFilePath(jambuDir)
	st, err := loadFactsStore(path)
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
	if cand.Status != FactStatusPendingConflict {
		return "", fmt.Errorf("fato '%s' não está pendente (status atual: %s)", cand.ID, cand.Status)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	cand.ResolvedAt = now
	cand.ResolvedBy = resolvedBy

	if action == "rejeitar" {
		cand.Status = FactStatusRejected
		if err := saveFactsStore(path, st); err != nil {
			return "", err
		}
		return fmt.Sprintf("Conflito %s rejeitado por %s.", cand.ID, resolvedBy), nil
	}

	for i := range st.Facts {
		if st.Facts[i].ID == cand.ConflictsID && st.Facts[i].Status == FactStatusActive {
			st.Facts[i].Status = FactStatusSuperseded
			st.Facts[i].ValidTo = cand.ValidFrom
			st.Facts[i].ResolvedAt = now
			st.Facts[i].ResolvedBy = resolvedBy
			break
		}
	}
	cand.Status = FactStatusActive

	if err := saveFactsStore(path, st); err != nil {
		return "", err
	}
	return fmt.Sprintf("Conflito %s aprovado por %s. Fato %s encerrado em %s.", cand.ID, resolvedBy, cand.ConflictsID, cand.ValidFrom), nil
}
