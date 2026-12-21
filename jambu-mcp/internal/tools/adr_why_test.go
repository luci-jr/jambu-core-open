package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsultarWhyADRs(t *testing.T) {
	dir := t.TempDir()
	adr := `---
id: "0011"
title: "Memória Bi-Temporal"
status: "Aceito"
date: "2026-12-21"
supersedes:
  - "0003"
superseded_by: []
rejected_alternatives:
  - "Usar Python/uvx"
evidence:
  - "Estudo do MIRSAD"
---

# ADR 0011: Memória Bi-Temporal

* **Status:** Aceito
* **Data:** 2026-12-21

## 2. Decisão Arquitetural
Adotar fatos bi-temporais em Go nativo com fila de conflitos humana.
`
	if err := os.WriteFile(filepath.Join(dir, "0011-memoria-bi-temporal.md"), []byte(adr), 0600); err != nil {
		t.Fatalf("erro ao criar ADR de teste: %v", err)
	}

	res, err := consultarWhyADRs(dir, "0011", 3)
	if err != nil {
		t.Fatalf("erro em consultarWhyADRs: %v", err)
	}

	for _, esperado := range []string{"ADR 0011", "Memória Bi-Temporal", "0003", "Usar Python/uvx", "Estudo do MIRSAD", "fatos bi-temporais em Go nativo"} {
		if !strings.Contains(res, esperado) {
			t.Errorf("resposta não contém %q:\n%s", esperado, res)
		}
	}
}
