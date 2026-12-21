// Package tools implementa as ferramentas do servidor MCP.
package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegistrarToolsADR adiciona as ferramentas de governança de Architecture Decision Records
func RegistrarToolsADR(s *server.MCPServer, paths *config.Paths) {
	// 1. Tool de Listagem: jambu_core_listar_adrs
	toolListar := mcp.NewTool("jambu_core_listar_adrs",
		mcp.WithDescription("Lista todos os Architecture Decision Records (ADRs) oficiais do ecossistema Jambu Core com status e data."),
	)

	s.AddTool(toolListar, func(_ context.Context, _ mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if paths.ADRsDir == "" {
			return mcp.NewToolResultError("Diretório de ADRs não configurado"), nil
		}

		arquivos, err := os.ReadDir(paths.ADRsDir)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao ler diretório de ADRs (%s): %v", paths.ADRsDir, err)), nil
		}

		sort.Slice(arquivos, func(i, j int) bool {
			return arquivos[i].Name() < arquivos[j].Name()
		})

		var linhas []string
		linhas = append(linhas, "| ID | Título da Decisão Arquitetural | Status | Data | Arquivo |")
		linhas = append(linhas, "| :--- | :--- | :--- | :--- | :--- |")

		var contagem int
		for _, arq := range arquivos {
			nome := arq.Name()
			if arq.IsDir() || !strings.HasSuffix(nome, ".md") || nome == "0000-template.md" {
				continue
			}

			caminhoCompleto := filepath.Clean(filepath.Join(paths.ADRsDir, nome))
			// #nosec G304 -- leitura segura de arquivos controlados no diretorio de ADRs
			dados, err := os.ReadFile(caminhoCompleto)
			if err != nil {
				continue
			}

			titulo, status, data := extrairMetadadosADR(string(dados), nome)
			linhas = append(linhas, fmt.Sprintf("| `%s` | %s | **%s** | %s | [%s](file://%s) |",
				extrairNumeroADR(nome), titulo, status, data, nome, caminhoCompleto))
			contagem++
		}

		if contagem == 0 {
			return mcp.NewToolResultText("Nenhum ADR registrado no momento. Utilize `jambu_core_gerar_adr` para registrar a primeira decisão."), nil
		}

		resultado := fmt.Sprintf("### 🏛️ Architecture Decision Records (ADRs) do Ecossistema Jambu Core (%d registros)\n\n%s",
			contagem, strings.Join(linhas, "\n"))

		return mcp.NewToolResultText(resultado), nil
	})

	// 2. Tool de Criação: jambu_core_gerar_adr
	toolGerar := mcp.NewTool("jambu_core_gerar_adr",
		mcp.WithDescription("Gera e registra um novo Architecture Decision Record (ADR) padronizado no diretório jambu-core/docs/adrs/"),
		mcp.WithNumber("numero", mcp.Required(), mcp.Description("Número sequencial do ADR (ex: 4 para ADR 0004)")),
		mcp.WithString("titulo", mcp.Required(), mcp.Description("Título conciso da decisão (ex: 'Adoção de Cache Distribuído no Gateway')")),
		mcp.WithString("status", mcp.Description("Status da decisão: 'Aceito' (padrão), 'Proposto', 'Substituído'")),
		mcp.WithString("contexto", mcp.Required(), mcp.Description("Contexto operacional e declaração do problema que motivou a decisão")),
		mcp.WithString("decisao", mcp.Required(), mcp.Description("Descrição objetiva da decisão técnica adotada")),
		mcp.WithString("consequencias", mcp.Required(), mcp.Description("Impactos positivos (ganhos) e riscos mitigados/trade-offs")),
		mcp.WithString("supersedes", mcp.Description("IDs de ADRs substituídos por esta decisão, separados por vírgula (ex: '0004, 0005')")),
		mcp.WithString("superseded_by", mcp.Description("IDs de ADRs que substituíram esta decisão, separados por vírgula")),
		mcp.WithString("rejected_alternatives", mcp.Description("Alternativas descartadas separadas por ponto e vírgula ';'")),
		mcp.WithString("evidence", mcp.Description("Evidências ou fontes que embasaram a decisão separadas por ponto e vírgula ';'")),
	)

	s.AddTool(toolGerar, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		numero := int(request.GetFloat("numero", 0))
		if numero <= 0 {
			return mcp.NewToolResultError("O parâmetro 'numero' deve ser um inteiro positivo maior que zero."), nil
		}

		titulo, err := request.RequireString("titulo")
		if err != nil || strings.TrimSpace(titulo) == "" {
			return mcp.NewToolResultError("O parâmetro 'titulo' é obrigatório."), nil
		}

		contexto, err := request.RequireString("contexto")
		if err != nil || strings.TrimSpace(contexto) == "" {
			return mcp.NewToolResultError("O parâmetro 'contexto' é obrigatório."), nil
		}

		decisao, err := request.RequireString("decisao")
		if err != nil || strings.TrimSpace(decisao) == "" {
			return mcp.NewToolResultError("O parâmetro 'decisao' é obrigatório."), nil
		}

		consequencias, err := request.RequireString("consequencias")
		if err != nil || strings.TrimSpace(consequencias) == "" {
			return mcp.NewToolResultError("O parâmetro 'consequencias' é obrigatório."), nil
		}

		status := strings.TrimSpace(request.GetString("status", "Aceito"))
		if status == "" {
			status = "Aceito"
		}

		supersedes := dividirLista(request.GetString("supersedes", ""), ",")
		supersededBy := dividirLista(request.GetString("superseded_by", ""), ",")
		alternativasRejeitadas := dividirLista(request.GetString("rejected_alternatives", ""), ";")
		evidencias := dividirLista(request.GetString("evidence", ""), ";")

		// #nosec G301 -- diretorio com permissoes restritas 0750
		if err := os.MkdirAll(paths.ADRsDir, 0750); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao criar pasta de ADRs: %v", err)), nil
		}

		slug := slugificar(titulo)
		nomeArquivo := fmt.Sprintf("%04d-%s.md", numero, slug)
		caminhoDestino := filepath.Clean(filepath.Join(paths.ADRsDir, nomeArquivo))

		dataHoje := time.Now().Format("2006-01-02")
		frontmatter := montarFrontmatterADR(numero, strings.TrimSpace(titulo), status, dataHoje, supersedes, supersededBy, alternativasRejeitadas, evidencias)
		conteudo := fmt.Sprintf(`%s# ADR %04d: %s

* **Status:** %s
* **Data:** %s
* **Autor:** Lucivaldo Junior & Lucy (Orquestrador)
* **Decisores:** Lucivaldo Junior (Tech Lead Sênior) & Lucy (Arquiteto)

---

## 1. Contexto & Declaração do Problema
%s

---

## 2. Decisão Arquitetural
%s

---

## 3. Consequências & Trade-offs
%s

---

## 4. Conformidade & Validação (DoD)
* [x] Decisão registrada formalmente no diretório canônico de ADRs.
* [x] Sincronização e paridade com a memória do Lucy.
`, frontmatter, numero, strings.TrimSpace(titulo), status, dataHoje, strings.TrimSpace(contexto), strings.TrimSpace(decisao), strings.TrimSpace(consequencias))

		// #nosec G306 -- escrita segura de arquivo de ADR com permissao restrita 0600
		if err := os.WriteFile(caminhoDestino, []byte(conteudo), 0600); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao gravar arquivo de ADR: %v", err)), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf("ADR %04d criado com sucesso em: %s", numero, caminhoDestino)), nil
	})

	// 3. Tool de Consulta de Justificativa: jambu_core_why
	toolWhy := mcp.NewTool("jambu_core_why",
		mcp.WithDescription("Responde rapidamente 'por que adotamos X?' consultando ADRs por número ou termo, retornando decisão, alternativas rejeitadas, evidências e cadeia supersedes/superseded_by."),
		mcp.WithString("consulta", mcp.Required(), mcp.Description("Número do ADR (ex: '0011') ou termo-chave da decisão (ex: 'Evolution Go', 'SQLite', 'bi-temporal')")),
		mcp.WithNumber("limite", mcp.Description("Número máximo de ADRs retornados (padrão: 3)")),
	)

	s.AddTool(toolWhy, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		consulta, err := request.RequireString("consulta")
		if err != nil || strings.TrimSpace(consulta) == "" {
			return mcp.NewToolResultError("O parâmetro 'consulta' é obrigatório."), nil
		}

		limite := int(request.GetFloat("limite", 3))
		if limite <= 0 {
			limite = 3
		}

		resultado, err := consultarWhyADRs(paths.ADRsDir, consulta, limite)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(resultado), nil
	})
}

func dividirLista(raw string, sep string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(raw, sep) {
		limpo := strings.TrimSpace(item)
		if limpo != "" {
			out = append(out, limpo)
		}
	}
	return out
}

func formatarListaYAML(chave string, itens []string) string {
	if len(itens) == 0 {
		return fmt.Sprintf("%s: []\n", chave)
	}
	var b strings.Builder
	b.WriteString(chave + ":\n")
	for _, item := range itens {
		escapado := strings.ReplaceAll(item, `"`, `\"`)
		b.WriteString(fmt.Sprintf("  - \"%s\"\n", escapado))
	}
	return b.String()
}

func montarFrontmatterADR(numero int, titulo, status, data string, supersedes, supersededBy, alternativas, evidencias []string) string {
	tituloEsc := strings.ReplaceAll(titulo, `"`, `\"`)
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString(fmt.Sprintf("id: \"%04d\"\n", numero))
	b.WriteString(fmt.Sprintf("title: \"%s\"\n", tituloEsc))
	b.WriteString(fmt.Sprintf("status: \"%s\"\n", status))
	b.WriteString(fmt.Sprintf("date: \"%s\"\n", data))
	b.WriteString(formatarListaYAML("supersedes", supersedes))
	b.WriteString(formatarListaYAML("superseded_by", supersededBy))
	b.WriteString(formatarListaYAML("rejected_alternatives", alternativas))
	b.WriteString(formatarListaYAML("evidence", evidencias))
	b.WriteString("---\n\n")
	return b.String()
}

type resumoADR struct {
	ID                   string
	Titulo               string
	Status               string
	Data                 string
	Arquivo              string
	Supersedes           []string
	SupersededBy         []string
	RejectedAlternatives []string
	Evidence             []string
	ResumoDecisao        string
}

func consultarWhyADRs(adrsDir, consulta string, limite int) (string, error) {
	if adrsDir == "" {
		return "", fmt.Errorf("diretório de ADRs não configurado")
	}

	arquivos, err := os.ReadDir(adrsDir)
	if err != nil {
		return "", fmt.Errorf("erro ao ler diretório de ADRs (%s): %w", adrsDir, err)
	}

	sort.Slice(arquivos, func(i, j int) bool {
		return arquivos[i].Name() < arquivos[j].Name()
	})

	q := strings.ToLower(strings.TrimSpace(consulta))
	var encontrados []resumoADR

	for _, arq := range arquivos {
		nome := arq.Name()
		if arq.IsDir() || !strings.HasSuffix(nome, ".md") || nome == "0000-template.md" {
			continue
		}

		caminho := filepath.Clean(filepath.Join(adrsDir, nome))
		// #nosec G304 -- leitura segura de arquivos controlados no diretorio de ADRs
		dados, err := os.ReadFile(caminho)
		if err != nil {
			continue
		}
		conteudo := string(dados)
		id := extrairNumeroADR(nome)

		if id == q || strings.TrimLeft(id, "0") == strings.TrimLeft(q, "0") || strings.Contains(strings.ToLower(nome), q) || strings.Contains(strings.ToLower(conteudo), q) {
			titulo, status, data := extrairMetadadosADR(conteudo, nome)
			fm := extrairFrontmatterADR(conteudo)
			encontrados = append(encontrados, resumoADR{
				ID:                   id,
				Titulo:               titulo,
				Status:               status,
				Data:                 data,
				Arquivo:              nome,
				Supersedes:           fm["supersedes"],
				SupersededBy:         fm["superseded_by"],
				RejectedAlternatives: fm["rejected_alternatives"],
				Evidence:             fm["evidence"],
				ResumoDecisao:        extrairResumoSecaoADR(conteudo, "## 2."),
			})
			if len(encontrados) >= limite {
				break
			}
		}
	}

	if len(encontrados) == 0 {
		return fmt.Sprintf("Nenhum ADR encontrado para a consulta '%s'.", consulta), nil
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("### 🧠 Why (ADRs correspondentes a '%s' — %d resultado(s))\n", consulta, len(encontrados)))
	for _, r := range encontrados {
		b.WriteString(fmt.Sprintf("\n#### ADR %s — %s\n", r.ID, r.Titulo))
		b.WriteString(fmt.Sprintf("- **Status:** %s | **Data:** %s | **Arquivo:** `%s`\n", r.Status, r.Data, r.Arquivo))
		if len(r.Supersedes) > 0 {
			b.WriteString(fmt.Sprintf("- **Substitui (supersedes):** %s\n", strings.Join(r.Supersedes, ", ")))
		}
		if len(r.SupersededBy) > 0 {
			b.WriteString(fmt.Sprintf("- **Substituído por (superseded_by):** %s\n", strings.Join(r.SupersededBy, ", ")))
		}
		if len(r.RejectedAlternatives) > 0 {
			b.WriteString(fmt.Sprintf("- **Alternativas rejeitadas:** %s\n", strings.Join(r.RejectedAlternatives, "; ")))
		}
		if len(r.Evidence) > 0 {
			b.WriteString(fmt.Sprintf("- **Evidências:** %s\n", strings.Join(r.Evidence, "; ")))
		}
		if r.ResumoDecisao != "" {
			b.WriteString(fmt.Sprintf("- **Resumo da decisão:** %s\n", r.ResumoDecisao))
		}
	}
	return strings.TrimSpace(b.String()), nil
}

func extrairFrontmatterADR(conteudo string) map[string][]string {
	res := make(map[string][]string)
	if !strings.HasPrefix(conteudo, "---\n") && !strings.HasPrefix(conteudo, "---\r\n") {
		return res
	}
	conteudoNorm := strings.ReplaceAll(conteudo, "\r\n", "\n")
	partes := strings.SplitN(conteudoNorm, "\n---\n", 2)
	if len(partes) < 2 {
		return res
	}

	linhas := strings.Split(strings.TrimPrefix(partes[0], "---\n"), "\n")
	chaveAtual := ""
	for _, l := range linhas {
		trim := strings.TrimSpace(l)
		if trim == "" {
			continue
		}
		if strings.HasPrefix(trim, "- ") && chaveAtual != "" {
			val := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trim, "- ")), `"`)
			if val != "" {
				res[chaveAtual] = append(res[chaveAtual], val)
			}
			continue
		}
		if idx := strings.Index(trim, ":"); idx > 0 {
			k := strings.TrimSpace(trim[:idx])
			v := strings.TrimSpace(trim[idx+1:])
			chaveAtual = k
			if v != "" && v != "[]" {
				res[k] = append(res[k], strings.Trim(v, `"`))
				chaveAtual = ""
			}
		}
	}
	return res
}

func extrairResumoSecaoADR(conteudo, prefixo string) string {
	conteudoNorm := strings.ReplaceAll(conteudo, "\r\n", "\n")
	linhas := strings.Split(conteudoNorm, "\n")
	capturando := false
	var buf []string
	for _, l := range linhas {
		trim := strings.TrimSpace(l)
		if !capturando {
			if strings.HasPrefix(trim, prefixo) {
				capturando = true
			}
			continue
		}
		if strings.HasPrefix(trim, "## ") || trim == "---" {
			break
		}
		if trim != "" {
			buf = append(buf, trim)
		}
		if len(strings.Join(buf, " ")) >= 320 {
			break
		}
	}
	texto := strings.Join(buf, " ")
	if len(texto) > 360 {
		texto = texto[:357] + "..."
	}
	return texto
}

func extrairNumeroADR(nomeArquivo string) string {
	parts := strings.Split(nomeArquivo, "-")
	if len(parts) > 0 {
		return parts[0]
	}
	return "ADR"
}

func extrairMetadadosADR(conteudo string, fallbackNome string) (string, string, string) {
	titulo := fallbackNome
	status := "Aceito"
	data := time.Now().Format("2006-01-02")

	linhas := strings.Split(conteudo, "\n")
	for _, l := range linhas {
		lTrim := strings.TrimSpace(l)
		if strings.HasPrefix(lTrim, "# ADR ") || strings.HasPrefix(lTrim, "# ") {
			idx := strings.Index(lTrim, ":")
			if idx != -1 && idx < len(lTrim)-1 {
				titulo = strings.TrimSpace(lTrim[idx+1:])
			} else {
				titulo = strings.TrimPrefix(lTrim, "# ")
			}
		} else if strings.Contains(lTrim, "**Status:**") {
			parts := strings.Split(lTrim, "**Status:**")
			if len(parts) > 1 {
				status = strings.TrimSpace(parts[1])
			}
		} else if strings.Contains(lTrim, "**Data:**") {
			parts := strings.Split(lTrim, "**Data:**")
			if len(parts) > 1 {
				data = strings.TrimSpace(parts[1])
			}
		}
	}
	return titulo, status, data
}

func slugificar(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	reg := regexp.MustCompile(`[^a-z0-9]+`)
	slug := reg.ReplaceAllString(s, "-")
	return strings.Trim(slug, "-")
}
