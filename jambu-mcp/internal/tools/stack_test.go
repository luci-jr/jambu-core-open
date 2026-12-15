package tools_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/luci-jr/jambu-mcp/internal/tools"
)

func TestDetectarStackProjeto(t *testing.T) {
	tmp := t.TempDir()

	_ = os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module exemplo.com/app\n\ngo 1.22\n"), 0600)
	_ = os.WriteFile(filepath.Join(tmp, "package.json"), []byte(`{
		"dependencies": {"@angular/core": "^21.0.0", "tailwindcss": "^3.4.0"},
		"devDependencies": {"@playwright/test": "^1.50.0"},
		"scripts": {"test": "ng test", "build": "ng build"}
	}`), 0600)
	_ = os.WriteFile(filepath.Join(tmp, "Dockerfile"), []byte("FROM alpine:3.20\n"), 0600)

	info := tools.DetectarStackProjeto(tmp)
	rel := tools.FormatarRelatorioStack(info)

	for _, esperado := range []string{"Go", "JavaScript/TypeScript", "Angular", "Tailwind CSS", "Playwright", "Docker", "go test ./...", "npm test", "angular-signals-architect", "go-concurrency-patterns"} {
		if !strings.Contains(rel, esperado) {
			t.Errorf("esperava '%s' no relatório de stack, obteve:\n%s", esperado, rel)
		}
	}
}
