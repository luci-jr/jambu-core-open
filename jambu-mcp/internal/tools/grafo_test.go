package tools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/luci-jr/jambu-mcp/internal/config"
)

func TestGrafoVivoQuatroCamadas(t *testing.T) {
	root := t.TempDir()
	agentes := filepath.Join(root, "agentes")
	adrsDir := filepath.Join(root, "docs", "adrs")
	vaultDir := filepath.Join(root, "vault", "bugs")
	tasksDir := filepath.Join(root, "tasks")
	estadosDir := filepath.Join(agentes, "estado_tarefas")

	for _, dir := range []string{adrsDir, vaultDir, tasksDir, estadosDir} {
		if err := os.MkdirAll(dir, 0750); err != nil {
			t.Fatalf("erro criando %s: %v", dir, err)
		}
	}

	// Camada 2: ADR + Vault com [[wikilink]]
	adr0011 := "# ADR 0011: Memória Bi-Temporal\n"
	adr0012 := "# ADR 0012: Grafo Vivo\nDepende de [[0011-memoria-bi-temporal]] e [[postmortem-ssh]].\n"
	notaVault := "# Post-mortem SSH\nRelacionado a [[0011-memoria-bi-temporal]].\n"
	if err := os.WriteFile(filepath.Join(adrsDir, "0011-memoria-bi-temporal.md"), []byte(adr0011), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(adrsDir, "0012-grafo-vivo.md"), []byte(adr0012), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(vaultDir, "postmortem-ssh.md"), []byte(notaVault), 0600); err != nil {
		t.Fatal(err)
	}

	// Camada 3: Fato bi-temporal com agente
	paths := &config.Paths{
		JambuCoreDir:   root,
		JambuCoreIADir: agentes,
		ADRsDir:        adrsDir,
		VaultDir:       filepath.Join(root, "vault"),
		EstadosDir:     estadosDir,
	}
	if _, _, err := registrarFatoNoStore(caminhoStoreFatos(paths), "evolution-go", "versao", "0.7.2", "2026-12-24", "sysops", "swarm"); err != nil {
		t.Fatalf("erro registrando fato: %v", err)
	}

	// Camada 4: Tarefa aberta + snapshot
	todo := `# Tasks
- [ ] **[MESA-CHEF-HARDWARE] Homologar impressora ESC/POS**
  - **Projeto:** MesaChef
  - **Responsável:** @backend
- [x] **[FECHADA-01] Tarefa concluída não deve entrar**
`
	if err := os.WriteFile(filepath.Join(tasksDir, "todo.md"), []byte(todo), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(estadosDir, "tarefa-alpha.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}

	g := construirGrafoJambuCore(paths)

	// Verifica seemente preservada
	if _, ok := g["backup_jambu_core.sh"]; !ok {
		t.Fatal("esperava nó semente backup_jambu_core.sh preservado")
	}
	// Verifica aresta ADR -> ADR via wikilink
	if !contemString(g["0012-grafo-vivo"].DependeDe, "0011-memoria-bi-temporal") {
		t.Fatalf("esperava 0012-grafo-vivo -> 0011-memoria-bi-temporal, obteve %v", g["0012-grafo-vivo"].DependeDe)
	}
	if !contemString(g["0011-memoria-bi-temporal"].ImpactaDiretamente, "0012-grafo-vivo") {
		t.Fatalf("esperava aresta reversa em 0011-memoria-bi-temporal, obteve %v", g["0011-memoria-bi-temporal"].ImpactaDiretamente)
	}
	// Verifica fato bi-temporal + agente
	if _, ok := g["evolution-go"]; !ok {
		t.Fatal("esperava nó evolution-go vindo do store de fatos")
	}
	if !contemString(g["@sysops"].DependeDe, "evolution-go") {
		t.Fatalf("esperava @sysops conectado a evolution-go, obteve %+v", g["@sysops"])
	}
	// Verifica tarefa aberta -> projeto e responsável, e concluída excluída
	if _, ok := g["FECHADA-01"]; ok {
		t.Fatal("tarefa concluída não deveria entrar no grafo de tarefas abertas")
	}
	if !contemString(g["MESA-CHEF-HARDWARE"].DependeDe, "projeto:mesachef") || !contemString(g["MESA-CHEF-HARDWARE"].DependeDe, "@backend") {
		t.Fatalf("esperava tarefa ligada a projeto:mesachef e @backend, obteve %+v", g["MESA-CHEF-HARDWARE"])
	}
	// Verifica snapshot conectado a estado_tarefas
	if !contemString(g["estado_tarefas"].ImpactaDiretamente, "snapshot:tarefa-alpha") {
		t.Fatalf("esperava snapshot:tarefa-alpha conectado a estado_tarefas, obteve %v", g["estado_tarefas"].ImpactaDiretamente)
	}
}

func contemString(slice []string, alvo string) bool {
	for _, s := range slice {
		if s == alvo {
			return true
		}
	}
	return false
}
