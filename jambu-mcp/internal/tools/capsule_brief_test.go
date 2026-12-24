package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
)

func setupAmbienteCapsuleBrief(t *testing.T) *config.Paths {
	t.Helper()
	root := t.TempDir()
	agentes := filepath.Join(root, "agentes")
	memMod := filepath.Join(agentes, "memoria")
	adrsDir := filepath.Join(root, "docs", "adrs")
	tasksDir := filepath.Join(root, "tasks")

	for _, dir := range []string{memMod, adrsDir, tasksDir} {
		if err := os.MkdirAll(dir, 0750); err != nil {
			t.Fatalf("erro criando dir %s: %v", dir, err)
		}
	}

	regras := `# Módulo 02
## 1. Identidade & Postura de Lucy
* Nome Oficial: Lucy.
* Tratamento: tu (paraense).

## 2. Proibições Absolutas
* Proibido Mermaid.
* Proibido auto-commit.
`
	if err := os.WriteFile(filepath.Join(memMod, "02_regras_e_politicas.md"), []byte(regras), 0600); err != nil {
		t.Fatalf("erro gravando regras: %v", err)
	}
	stack := "Go 1.22+ prioritário. Evolution Go 0.7.2.\n"
	if err := os.WriteFile(filepath.Join(memMod, "01_stack_e_arquitetura.md"), []byte(stack), 0600); err != nil {
		t.Fatalf("erro gravando stack: %v", err)
	}
	todo := `# Tasks
- [ ] **[MESACHEF-01] Homologar impressora ESC/POS no MesaChef**
- [x] **[CONCLUIDA] Tarefa já encerrada**
- [ ] **[JAMBU-02] Revisar FTS5**
`
	if err := os.WriteFile(filepath.Join(tasksDir, "todo.md"), []byte(todo), 0600); err != nil {
		t.Fatalf("erro gravando todo: %v", err)
	}
	adr := "# ADR 0012: MesaChef & Prompt Capsule\nStatus: Aceito\n"
	if err := os.WriteFile(filepath.Join(adrsDir, "0012-mesachef-prompt-capsule.md"), []byte(adr), 0600); err != nil {
		t.Fatalf("erro gravando adr: %v", err)
	}

	return &config.Paths{
		JambuCoreDir:      root,
		JambuCoreIADir:    agentes,
		MemoriaModularDir: memMod,
		ADRsDir:           adrsDir,
	}
}

func TestPromptCapsuleDeterministicaEETag(t *testing.T) {
	paths := setupAmbienteCapsuleBrief(t)

	c1, err := montarPromptCapsule(paths, "core", 12000, true)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	c2, err := montarPromptCapsule(paths, "core", 12000, true)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !c1.Populated || !c1.Complete {
		t.Fatalf("esperava capsule populada e completa: %+v", c1)
	}
	if c1.ETag == "" || c1.ETag != c2.ETag || c1.Text != c2.Text {
		t.Fatalf("ETag/texto não determinísticos: %q vs %q", c1.ETag, c2.ETag)
	}
	if !strings.Contains(c1.Text, "[identidade]") || !strings.Contains(c1.Text, "[restricoes]") {
		t.Fatalf("slots esperados ausentes em text: %s", c1.Text)
	}
}

func TestPromptCapsuleDetectaSlotDuplicadoEOmitePorOrcamento(t *testing.T) {
	paths := setupAmbienteCapsuleBrief(t)
	storePath := caminhoStoreFatos(paths)

	// Inserir manualmente dois fatos active no mesmo slot 'principios' para simular colisão legada/importada
	st := &storeFatos{
		NextSeq: 3,
		Facts: []Fato{
			{ID: "F-0001", Subject: "core", Predicate: "principios", Object: "Simplicidade primeiro", Status: fatoStatusActive, ValidFrom: "2026-10-01"},
			{ID: "F-0002", Subject: "lucy", Predicate: "principios", Object: "Abstração máxima", Status: fatoStatusActive, ValidFrom: "2026-10-02"},
		},
	}
	if err := salvarStoreFatos(storePath, st); err != nil {
		t.Fatalf("erro salvando store: %v", err)
	}

	c, err := montarPromptCapsule(paths, "core", 12000, true)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if c.Complete {
		t.Fatalf("esperava complete=false quando há slot duplicado: %+v", c)
	}
	if len(c.DuplicateSlots) != 1 || c.DuplicateSlots[0] != "principios" {
		t.Fatalf("esperava duplicate_slots=[principios], obteve %v", c.DuplicateSlots)
	}
	if strings.Contains(c.Text, "[principios]") {
		t.Fatalf("slot duplicado não deveria aparecer no text: %s", c.Text)
	}

	// Teste de orçamento curto: deve omitir slots inteiros
	cCurta, err := montarPromptCapsule(paths, "core", 90, true)
	if err != nil {
		t.Fatalf("erro inesperado com max_chars curto: %v", err)
	}
	if cCurta.CharCount > 90 {
		t.Fatalf("estourou max_chars: %d > 90", cCurta.CharCount)
	}
	if len(cCurta.OmittedSlots) == 0 || cCurta.Complete {
		t.Fatalf("esperava slots omitidos e complete=false: %+v", cCurta)
	}
}

func TestPromptCapsuleProjeto(t *testing.T) {
	paths := setupAmbienteCapsuleBrief(t)
	storePath := caminhoStoreFatos(paths)

	if _, _, err := registrarFatoNoStore(storePath, "mesachef", "versao", "2.4.0", "2026-12-08", "lucy", "release"); err != nil {
		t.Fatalf("erro registrando fato: %v", err)
	}

	c, err := montarPromptCapsule(paths, "project:mesachef", 12000, true)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if !c.Populated || !strings.Contains(c.Text, "2.4.0") || !strings.Contains(c.Text, "MESACHEF-01") || !strings.Contains(c.Text, "0012-mesachef-prompt-capsule.md") {
		t.Fatalf("capsule de projeto incompleta: %+v", c)
	}
}

func TestGerarBriefJambu(t *testing.T) {
	paths := setupAmbienteCapsuleBrief(t)
	storePath := caminhoStoreFatos(paths)

	// Fato antigo (stale) + conflito pendente
	st := &storeFatos{
		NextSeq: 3,
		Facts: []Fato{
			{ID: "F-0001", Subject: "evolution-go", Predicate: "versao", Object: "0.7.1", Status: fatoStatusActive, ValidFrom: "2026-09-01", RecordedAt: "2026-09-01T10:00:00Z"},
			{ID: "F-0002", Subject: "evolution-go", Predicate: "versao", Object: "0.7.2", Status: fatoStatusPendingConflict, ConflictsID: "F-0001", SourceAgent: "whatsapp", ValidFrom: "2026-12-20"},
		},
	}
	if err := salvarStoreFatos(storePath, st); err != nil {
		t.Fatalf("erro salvando store: %v", err)
	}

	agora := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	brief := gerarBriefJambu(paths, agora, 30, 10, 5)

	for _, esperado := range []string{"Conflitos Pendentes (1)", "F-0002", "MESACHEF-01", "Fatos Stale (> 30 dias) (1)", "F-0001", "0012-mesachef-prompt-capsule.md"} {
		if !strings.Contains(brief, esperado) {
			t.Fatalf("esperava %q no brief:\n%s", esperado, brief)
		}
	}
}
