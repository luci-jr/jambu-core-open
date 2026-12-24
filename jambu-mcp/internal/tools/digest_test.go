package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGerarDigestSemanal(t *testing.T) {
	paths := setupAmbienteCapsuleBrief(t)
	agora := time.Now().UTC()

	// Fato recente da semana
	if _, _, err := registrarFatoNoStore(caminhoStoreFatos(paths), "jambu-core", "versao", "3.4.2", agora.Format("2006-01-02"), "lucy", "release"); err != nil {
		t.Fatal(err)
	}
	// Garantir ADR dentro da janela
	adrPath := filepath.Join(paths.ADRsDir, "0012-mesachef-prompt-capsule.md")
	_ = os.Chtimes(adrPath, agora, agora)

	digest := GerarDigest(paths, agora, 7)
	for _, esperado := range []string{"Digest Semanal", "jambu-core.versao", "3.4.2", "MESACHEF-01", "0012-mesachef-prompt-capsule.md"} {
		if !strings.Contains(digest, esperado) {
			t.Fatalf("esperava %q no digest:\n%s", esperado, digest)
		}
	}
}
