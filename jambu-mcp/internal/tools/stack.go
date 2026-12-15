// Package tools - Jambu Core MCP Server
// Detecção automática da stack tecnológica e ferramentas recomendadas para um projeto
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type stackInfo struct {
	Diretorio  string
	Linguagens map[string]bool
	Frameworks map[string]bool
	Infra      map[string]bool
	Comandos   map[string]bool
	Skills     map[string]bool
	Manifestos []string
}

var pastasIgnoradasStack = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	".trash":       true,
	"dist":         true,
	"bin":          true,
	".venv":        true,
	"__pycache__":  true,
}

// RegistrarToolStack adiciona a ferramenta de detecção dinâmica de stack ao servidor MCP
func RegistrarToolStack(s *server.MCPServer, paths *config.Paths) {
	toolStack := mcp.NewTool("jambu_core_detectar_stack",
		mcp.WithDescription("Detecta automaticamente a stack tecnológica de um repositório ou diretório (linguagens, frameworks, bancos, infra Docker, comandos de teste/build e skills recomendadas). Use antes de assumir qualquer stack fixa."),
		mcp.WithString("diretorio", mcp.Description("Caminho do projeto a inspecionar (opcional; padrão: diretório de trabalho atual ou raiz do Jambu Core).")),
	)

	s.AddTool(toolStack, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		dir := strings.TrimSpace(request.GetString("diretorio", ""))
		if dir == "" {
			if cwd, err := os.Getwd(); err == nil && cwd != "" {
				dir = cwd
			} else {
				dir = paths.JambuCoreDir
			}
		}
		dir = filepath.Clean(dir)
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			return mcp.NewToolResultError(fmt.Sprintf("Diretório inválido ou inacessível: %s", dir)), nil
		}

		res := DetectarStackProjeto(dir)
		return mcp.NewToolResultText(FormatarRelatorioStack(res)), nil
	})
}

// DetectarStackProjeto inspeciona manifestos até profundidade 2 para identificar a stack real
func DetectarStackProjeto(raiz string) stackInfo {
	info := stackInfo{
		Diretorio:  raiz,
		Linguagens: make(map[string]bool),
		Frameworks: make(map[string]bool),
		Infra:      make(map[string]bool),
		Comandos:   make(map[string]bool),
		Skills:     make(map[string]bool),
	}

	_ = filepath.WalkDir(raiz, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(raiz, path)
		if err != nil {
			return nil
		}
		depth := 0
		if rel != "." {
			depth = strings.Count(rel, string(filepath.Separator)) + 1
		}
		if d.IsDir() {
			if rel != "." && (pastasIgnoradasStack[d.Name()] || depth > 2) {
				return filepath.SkipDir
			}
			if d.Name() == "wp-content" {
				info.Linguagens["PHP"] = true
				info.Frameworks["WordPress"] = true
			}
			return nil
		}

		nome := d.Name()
		switch {
		case nome == "go.mod":
			info.Manifestos = append(info.Manifestos, rel)
			info.Linguagens["Go"] = true
			info.Comandos["go test ./..."] = true
			info.Skills["go-concurrency-patterns"] = true
		case nome == "package.json":
			info.Manifestos = append(info.Manifestos, rel)
			analisarPackageJSON(path, &info)
		case nome == "pom.xml":
			info.Manifestos = append(info.Manifestos, rel)
			info.Linguagens["Java"] = true
			info.Comandos["mvn test"] = true
			if contemTexto(path, "spring-boot") {
				info.Frameworks["Spring Boot"] = true
				info.Skills["spring-boot-enterprise"] = true
			}
		case nome == "build.gradle" || nome == "build.gradle.kts":
			info.Manifestos = append(info.Manifestos, rel)
			info.Linguagens["Java/Kotlin"] = true
			info.Comandos["./gradlew test"] = true
			if contemTexto(path, "spring-boot") {
				info.Frameworks["Spring Boot"] = true
				info.Skills["spring-boot-enterprise"] = true
			}
		case nome == "composer.json":
			info.Manifestos = append(info.Manifestos, rel)
			info.Linguagens["PHP"] = true
			info.Comandos["composer test"] = true
		case nome == "pyproject.toml" || nome == "requirements.txt":
			info.Manifestos = append(info.Manifestos, rel)
			info.Linguagens["Python"] = true
			info.Comandos["pytest"] = true
		case nome == "Dockerfile" || strings.HasPrefix(nome, "docker-compose"):
			info.Manifestos = append(info.Manifestos, rel)
			info.Infra["Docker"] = true
			info.Skills["docker-swarm-traefik-ops"] = true
		case strings.HasSuffix(nome, ".yaml") && strings.Contains(rel, "stacks"):
			info.Infra["Docker Swarm"] = true
			info.Skills["docker-swarm-traefik-ops"] = true
			if contemTexto(path, "postgres") {
				info.Infra["PostgreSQL"] = true
				info.Skills["postgres-data-engineering"] = true
			}
			if contemTexto(path, "traefik") {
				info.Infra["Traefik"] = true
			}
		}
		return nil
	})

	info.Skills["tdd"] = true
	info.Skills["code-review"] = true
	return info
}

func analisarPackageJSON(path string, info *stackInfo) {
	// #nosec G304 -- caminho validado pela travessia controlada do workspace
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
		Scripts         map[string]string `json:"scripts"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return
	}
	info.Linguagens["JavaScript/TypeScript"] = true
	deps := make(map[string]bool)
	for k := range pkg.Dependencies {
		deps[k] = true
	}
	for k := range pkg.DevDependencies {
		deps[k] = true
	}

	if deps["@angular/core"] {
		info.Frameworks["Angular"] = true
		info.Skills["angular-signals-architect"] = true
	}
	if deps["next"] {
		info.Frameworks["Next.js"] = true
	}
	if deps["react"] {
		info.Frameworks["React"] = true
	}
	if deps["vue"] {
		info.Frameworks["Vue"] = true
	}
	if deps["tailwindcss"] {
		info.Frameworks["Tailwind CSS"] = true
	}
	if deps["@playwright/test"] || deps["playwright"] {
		info.Frameworks["Playwright"] = true
	}
	if deps["cypress"] {
		info.Frameworks["Cypress"] = true
	}
	if _, ok := pkg.Scripts["test"]; ok {
		info.Comandos["npm test"] = true
	}
	if _, ok := pkg.Scripts["build"]; ok {
		info.Comandos["npm run build"] = true
	}
}

func contemTexto(path, substr string) bool {
	// #nosec G304 -- caminho validado pela travessia controlada do workspace
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(data)), strings.ToLower(substr))
}

func mapaOrdenado(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// FormatarRelatorioStack gera um resumo compacto em Markdown da stack detectada
func FormatarRelatorioStack(s stackInfo) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Stack Detectada em `%s`\n\n", s.Diretorio))

	langs := mapaOrdenado(s.Linguagens)
	if len(langs) == 0 {
		sb.WriteString("- **Linguagens:** não detectadas automaticamente\n")
	} else {
		sb.WriteString(fmt.Sprintf("- **Linguagens:** %s\n", strings.Join(langs, ", ")))
	}

	if fws := mapaOrdenado(s.Frameworks); len(fws) > 0 {
		sb.WriteString(fmt.Sprintf("- **Frameworks / UI / QA:** %s\n", strings.Join(fws, ", ")))
	}
	if inf := mapaOrdenado(s.Infra); len(inf) > 0 {
		sb.WriteString(fmt.Sprintf("- **Infraestrutura / Dados:** %s\n", strings.Join(inf, ", ")))
	}
	if cmds := mapaOrdenado(s.Comandos); len(cmds) > 0 {
		sb.WriteString(fmt.Sprintf("- **Comandos de Validação:** `%s`\n", strings.Join(cmds, "`, `")))
	}
	if skills := mapaOrdenado(s.Skills); len(skills) > 0 {
		sb.WriteString(fmt.Sprintf("- **Skills Recomendadas:** %s\n", strings.Join(skills, ", ")))
	}
	if len(s.Manifestos) > 0 {
		sort.Strings(s.Manifestos)
		sb.WriteString(fmt.Sprintf("- **Manifestos encontrados:** %s\n", strings.Join(s.Manifestos, ", ")))
	}
	return sb.String()
}
