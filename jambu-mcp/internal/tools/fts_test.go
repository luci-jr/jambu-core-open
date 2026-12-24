package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luci-jr/jambu-mcp/internal/config"
)

func TestBuscaFTS5ComRankingEAcentos(t *testing.T) {
	root := t.TempDir()
	agentes := filepath.Join(root, "agentes")
	adrsDir := filepath.Join(root, "docs", "adrs")
	vaultDir := filepath.Join(root, "vault", "runbooks")

	for _, dir := range []string{agentes, adrsDir, vaultDir} {
		if err := os.MkdirAll(dir, 0750); err != nil {
			t.Fatal(err)
		}
	}

	mem := "## Arquitetura Go\nO servidor jambu-mcp usa SQLite FTS5 sem CGO para busca rápida.\n\n## Infraestrutura\nDocker Swarm com Traefik v3.\n"
	if err := os.WriteFile(filepath.Join(agentes, "memoria_lucy.md"), []byte(mem), 0600); err != nil {
		t.Fatal(err)
	}
	adr := "# ADR 0012: Cápsulas Determinísticas\nOtimização de prompt caching e busca FTS5.\n"
	if err := os.WriteFile(filepath.Join(adrsDir, "0012-capsula.md"), []byte(adr), 0600); err != nil {
		t.Fatal(err)
	}
	nota := "# Runbook Backup\nRestauração incremental do rclone.\n"
	if err := os.WriteFile(filepath.Join(vaultDir, "backup.md"), []byte(nota), 0600); err != nil {
		t.Fatal(err)
	}

	paths := &config.Paths{
		JambuCoreDir:   root,
		JambuCoreIADir: agentes,
		MemoriaPath:    filepath.Join(agentes, "memoria_lucy.md"),
		ADRsDir:        adrsDir,
		VaultDir:       filepath.Join(root, "vault"),
	}
	if _, _, err := registrarFatoNoStore(caminhoStoreFatos(paths), "evolution-go", "versao", "0.7.2", "2026-12-24", "sysops", "swarm"); err != nil {
		t.Fatal(err)
	}

	// Busca sem acento encontrando termo com acento ("capsulas")
	res, err := buscarNoFTS(paths, "capsulas", "adr", 5)
	if err != nil || !strings.Contains(res, "0012-capsula") {
		t.Fatalf("esperava encontrar ADR 0012 sem acento: %s (err=%v)", res, err)
	}

	// Busca exata de fato
	resFato, err := buscarNoFTS(paths, "0.7.2", "fato", 5)
	if err != nil || !strings.Contains(resFato, "evolution-go") {
		t.Fatalf("esperava encontrar fato evolution-go 0.7.2: %s (err=%v)", resFato, err)
	}

	// Busca global em todas as fontes
	resMem, err := buscarNoFTS(paths, "rapida", "todas", 10)
	if err != nil || !strings.Contains(resMem, "memoria") {
		t.Fatalf("esperava encontrar seção na memória: %s (err=%v)", resMem, err)
	}
}
