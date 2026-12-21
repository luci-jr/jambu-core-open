// Package tools - Jambu Core MCP Server
// Leitura segura de URLs externas e vagas do LinkedIn (Guest API + Jina Reader + fallback HTML)
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	maxWebBodyBytes    = 2 * 1024 * 1024 // 2 MB máximo por resposta HTTP
	maxWebOutputChars  = 15000           // Limite seguro para contexto de LLM / WhatsApp
	defaultWebTimeout  = 20 * time.Second
	defaultBrowserUA   = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36"
	defaultLinkedInAPI = "https://www.linkedin.com/jobs-guest/jobs/api/jobPosting"
	defaultJinaReader  = "https://r.jina.ai"
)

var (
	reLinkedInJobPath  = regexp.MustCompile(`/(?:comm/)?jobs/view/(?:[^/?#]*-)?(\d+)`)
	reHTMLScript       = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	reHTMLStyle        = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	reHTMLNoscript     = regexp.MustCompile(`(?is)<noscript[^>]*>.*?</noscript>`)
	reHTMLSvg          = regexp.MustCompile(`(?is)<svg[^>]*>.*?</svg>`)
	reHTMLListItem     = regexp.MustCompile(`(?i)<li[^>]*>`)
	reHTMLBlockEnd     = regexp.MustCompile(`(?i)</?(?:p|div|br|h[1-6]|tr|section|article|ul|ol)[^>]*>`)
	reHTMLTags         = regexp.MustCompile(`<[^>]+>`)
	reMultiNewlines    = regexp.MustCompile(`\n{3,}`)
	reMultiSpaces      = regexp.MustCompile(`[ \t]{2,}`)
	reLinkedInTitle    = regexp.MustCompile(`(?is)<h[12][^>]*class="[^"]*top-card-layout__title[^"]*"[^>]*>(.*?)</h[12]>`)
	reLinkedInCompany  = regexp.MustCompile(`(?is)<a[^>]*class="[^"]*topcard__org-name-link[^"]*"[^>]*>(.*?)</a>`)
	reLinkedInLocation = regexp.MustCompile(`(?is)<span[^>]*class="[^"]*topcard__flavor--bullet[^"]*"[^>]*>(.*?)</span>`)
	reLinkedInDesc     = regexp.MustCompile(`(?is)<div[^>]*class="[^"]*(?:show-more-less-html__markup|description__text)[^"]*"[^>]*>(.*?)</div>`)
)

type webFetcher struct {
	client          *http.Client
	linkedInAPIBase string
	jinaReaderBase  string
	skipSSRFCheck   bool // Apenas para testes unitários com httptest.NewServer em 127.0.0.1
}

func newDefaultWebFetcher() *webFetcher {
	return &webFetcher{
		client: &http.Client{
			Timeout: defaultWebTimeout,
		},
		linkedInAPIBase: defaultLinkedInAPI,
		jinaReaderBase:  defaultJinaReader,
	}
}

// RegistrarToolWeb adiciona a ferramenta de leitura de URLs externas ao servidor MCP.
func RegistrarToolWeb(s *server.MCPServer) {
	fetcher := newDefaultWebFetcher()

	toolLerURL := mcp.NewTool("jambu_core_ler_url",
		mcp.WithDescription("Lê e extrai o conteúdo textual/Markdown de uma URL externa (artigos, documentações, portais de vagas e links do LinkedIn Jobs /jobs/view/<id>). Use sempre que o usuário enviar um link para análise."),
		mcp.WithString("url", mcp.Required(), mcp.Description("URL completa começando com http:// ou https://")),
	)

	s.AddTool(toolLerURL, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		rawURL := strings.TrimSpace(request.GetString("url", ""))
		if rawURL == "" {
			return mcp.NewToolResultError("Informe uma URL válida começando com http:// ou https://."), nil
		}

		conteudo, err := fetcher.lerURL(ctx, rawURL)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Falha ao ler URL '%s': %v", rawURL, err)), nil
		}

		return mcp.NewToolResultText(conteudo), nil
	})

	runnerBase := strings.TrimRight(os.Getenv("JAMBU_RUNNER_URL"), "/")
	if runnerBase == "" {
		runnerBase = "https://host.lucivaldo.cloud"
	}

	toolThumb := mcp.NewTool("jambu_core_gerar_thumbnail",
		mcp.WithDescription("Gera 3 variações de thumbnail 1280x720 (PNG) no host local e retorna as URLs públicas para envio no WhatsApp. Use sempre que o usuário pedir para criar uma thumbnail, capa de vídeo ou arte de apresentação."),
		mcp.WithString("tema", mcp.Required(), mcp.Description("Tema ou título da thumbnail")),
	)
	s.AddTool(toolThumb, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tema := strings.TrimSpace(request.GetString("tema", ""))
		if tema == "" {
			return mcp.NewToolResultError("Informe o parâmetro 'tema'."), nil
		}
		runnerToken := os.Getenv("JAMBU_RUNNER_TOKEN")
		if runnerToken == "" {
			return mcp.NewToolResultError("JAMBU_RUNNER_TOKEN não configurado; defina a variável de ambiente para usar as ferramentas de geração."), nil
		}
		res, err := postRunnerJSON(ctx, runnerBase+"/api/thumbnail", runnerToken, map[string]string{"tema": tema}, 70*time.Second)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao gerar thumbnail: %v", err)), nil
		}
		return mcp.NewToolResultText(res), nil
	})

	toolVideo := mcp.NewTool("jambu_core_gerar_video",
		mcp.WithDescription("Gera um vídeo MP4 completo com narração em português (Edge-TTS), quadros estilo graphic novel e FFmpeg no host local, retornando a URL pública do MP4. Use sempre que o usuário pedir para criar um vídeo, short, reel ou animação."),
		mcp.WithString("tema", mcp.Required(), mcp.Description("Tema principal do vídeo")),
		mcp.WithString("formato", mcp.Description("Formato opcional: vertical (padrão) ou horizontal")),
	)
	s.AddTool(toolVideo, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		tema := strings.TrimSpace(request.GetString("tema", ""))
		if tema == "" {
			return mcp.NewToolResultError("Informe o parâmetro 'tema'."), nil
		}
		formato := strings.TrimSpace(request.GetString("formato", "vertical"))
		runnerToken := os.Getenv("JAMBU_RUNNER_TOKEN")
		if runnerToken == "" {
			return mcp.NewToolResultError("JAMBU_RUNNER_TOKEN não configurado; defina a variável de ambiente para usar as ferramentas de geração."), nil
		}
		res, err := postRunnerJSON(ctx, runnerBase+"/api/video", runnerToken, map[string]string{"tema": tema, "formato": formato}, 190*time.Second)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao gerar vídeo: %v", err)), nil
		}
		return mcp.NewToolResultText(res), nil
	})
}

func postRunnerJSON(ctx context.Context, endpoint, token string, payload map[string]string, timeout time.Duration) (string, error) {
	// Validação anti-SSRF: garante que o endpoint aponta para o host configurado
	parsedEndpoint, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("endpoint inválido: %w", err)
	}
	parsedBase, err := url.Parse(strings.TrimRight(os.Getenv("JAMBU_RUNNER_URL"), "/"))
	if err != nil || parsedBase.Host == "" {
		// Fallback para host padrão se env var não estiver parseável
		parsedBase, _ = url.Parse("https://host.lucivaldo.cloud")
	}
	if parsedEndpoint.Host != parsedBase.Host {
		return "", fmt.Errorf("SSRF bloqueado: endpoint host '%s' não corresponde ao host configurado '%s'", parsedEndpoint.Host, parsedBase.Host)
	}
	if parsedEndpoint.Scheme != "https" {
		return "", fmt.Errorf("SSRF bloqueado: apenas HTTPS permitido")
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes)) // #nosec G704 - URL validada contra host permitido
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Jambu-Token", token)

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req) // #nosec G704 - URL validada contra host permitido
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxWebBodyBytes))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return string(raw), nil
}

func (f *webFetcher) lerURL(ctx context.Context, rawURL string) (string, error) {
	parsed, err := validarURLSegura(rawURL, !f.skipSSRFCheck)
	if err != nil {
		return "", err
	}

	// 1. Caso especial: vaga do LinkedIn -> Guest API pública (evita tela de login)
	if jobID := extrairLinkedInJobID(parsed); jobID != "" {
		if md, err := f.lerVagaLinkedIn(ctx, jobID, rawURL); err == nil && strings.TrimSpace(md) != "" {
			return truncarTexto(md, maxWebOutputChars), nil
		}
	}

	// 2. Caminho padrão para URLs gerais: Jina Reader (Markdown limpo)
	if f.jinaReaderBase != "" {
		if md, err := f.lerViaJina(ctx, parsed.String()); err == nil && strings.TrimSpace(md) != "" {
			return truncarTexto(fmt.Sprintf("Conteúdo extraído de %s:\n\n%s", parsed.String(), md), maxWebOutputChars), nil
		}
	}

	// 3. Fallback: GET direto na URL + limpeza de HTML
	body, statusCode, err := f.httpGet(ctx, parsed.String(), map[string]string{
		"User-Agent":      defaultBrowserUA,
		"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
		"Accept-Language": "pt-BR,pt;q=0.9,en-US;q=0.8,en;q=0.7",
	})
	if err != nil {
		return "", err
	}
	if statusCode >= 400 {
		return "", fmt.Errorf("HTTP %d ao acessar a página", statusCode)
	}

	texto := limparHTMLParaTexto(body)
	if texto == "" {
		return "", fmt.Errorf("página retornou conteúdo vazio ou protegido contra leitura")
	}

	return truncarTexto(fmt.Sprintf("Conteúdo extraído de %s:\n\n%s", parsed.String(), texto), maxWebOutputChars), nil
}

func (f *webFetcher) lerVagaLinkedIn(ctx context.Context, jobID, originalURL string) (string, error) {
	endpoint := fmt.Sprintf("%s/%s", strings.TrimRight(f.linkedInAPIBase, "/"), jobID)
	body, statusCode, err := f.httpGet(ctx, endpoint, map[string]string{
		"User-Agent":      defaultBrowserUA,
		"Accept":          "text/html,application/xhtml+xml",
		"Accept-Language": "pt-BR,pt;q=0.9,en-US;q=0.8,en;q=0.7",
	})
	if err != nil {
		return "", err
	}
	if statusCode != http.StatusOK {
		return "", fmt.Errorf("LinkedIn Guest API retornou HTTP %d", statusCode)
	}

	titulo := extrairGrupoLimpo(reLinkedInTitle, body)
	empresa := extrairGrupoLimpo(reLinkedInCompany, body)
	local := extrairGrupoLimpo(reLinkedInLocation, body)
	descRaw := ""
	if m := reLinkedInDesc.FindStringSubmatch(body); len(m) > 1 {
		descRaw = limparHTMLParaTexto(m[1])
	}

	// Se não encontrou nem título nem descrição, considera fallback
	if titulo == "" && descRaw == "" {
		textoGeral := limparHTMLParaTexto(body)
		if len(textoGeral) < 80 {
			return "", fmt.Errorf("vaga do LinkedIn sem conteúdo estruturado")
		}
		return fmt.Sprintf("# Vaga LinkedIn (ID %s)\nLink: %s\n\n%s", jobID, originalURL, textoGeral), nil
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s\n", valorOuPadrao(titulo, "Vaga LinkedIn #"+jobID)))
	if empresa != "" {
		b.WriteString(fmt.Sprintf("- **Empresa:** %s\n", empresa))
	}
	if local != "" {
		b.WriteString(fmt.Sprintf("- **Local:** %s\n", local))
	}
	b.WriteString(fmt.Sprintf("- **Link:** %s\n\n", originalURL))
	if descRaw != "" {
		b.WriteString("## Descrição da Vaga\n\n")
		b.WriteString(descRaw)
	}
	return b.String(), nil
}

func (f *webFetcher) lerViaJina(ctx context.Context, targetURL string) (string, error) {
	jinaURL := fmt.Sprintf("%s/%s", strings.TrimRight(f.jinaReaderBase, "/"), targetURL)
	body, statusCode, err := f.httpGet(ctx, jinaURL, map[string]string{
		"Accept":     "text/markdown",
		"User-Agent": defaultBrowserUA,
	})
	if err != nil {
		return "", err
	}
	if statusCode != http.StatusOK {
		return "", fmt.Errorf("Jina Reader retornou HTTP %d", statusCode)
	}
	return strings.TrimSpace(body), nil
}

func (f *webFetcher) httpGet(ctx context.Context, targetURL string, headers map[string]string) (string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", 0, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	limited := io.LimitReader(resp.Body, maxWebBodyBytes)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return "", resp.StatusCode, err
	}
	return string(raw), resp.StatusCode, nil
}

// extrairLinkedInJobID extrai o ID numérico de URLs de vagas do LinkedIn.
func extrairLinkedInJobID(u *url.URL) string {
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, "linkedin.com") {
		return ""
	}
	if m := reLinkedInJobPath.FindStringSubmatch(u.Path); len(m) > 1 {
		return m[1]
	}
	if id := strings.TrimSpace(u.Query().Get("currentJobId")); id != "" && isDigits(id) {
		return id
	}
	return ""
}

// validarURLSegura garante esquema http/https e bloqueia acesso a rede interna/loopback (SSRF).
func validarURLSegura(rawURL string, checkDNS bool) (*url.URL, error) {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return nil, fmt.Errorf("URL inválida: %w", err)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("esquema '%s' não permitido; use http:// ou https://", parsed.Scheme)
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return nil, fmt.Errorf("URL sem hostname")
	}
	if !checkDNS {
		return parsed, nil
	}
	if host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return nil, fmt.Errorf("acesso bloqueado a host interno '%s'", host)
	}
	if ip := net.ParseIP(host); ip != nil {
		if isPrivateOrLoopbackIP(ip) {
			return nil, fmt.Errorf("acesso bloqueado a IP privado/loopback '%s'", host)
		}
		return parsed, nil
	}
	ips, err := net.LookupIP(host)
	if err == nil {
		for _, ip := range ips {
			if isPrivateOrLoopbackIP(ip) {
				return nil, fmt.Errorf("acesso bloqueado: '%s' resolve para IP interno", host)
			}
		}
	}
	return parsed, nil
}

func isPrivateOrLoopbackIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func limparHTMLParaTexto(rawHTML string) string {
	s := reHTMLScript.ReplaceAllString(rawHTML, " ")
	s = reHTMLStyle.ReplaceAllString(s, " ")
	s = reHTMLNoscript.ReplaceAllString(s, " ")
	s = reHTMLSvg.ReplaceAllString(s, " ")
	s = reHTMLListItem.ReplaceAllString(s, "\n• ")
	s = reHTMLBlockEnd.ReplaceAllString(s, "\n")
	s = reHTMLTags.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)

	lines := strings.Split(s, "\n")
	var cleaned []string
	for _, line := range lines {
		line = reMultiSpaces.ReplaceAllString(strings.TrimSpace(line), " ")
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}
	out := strings.Join(cleaned, "\n")
	return strings.TrimSpace(reMultiNewlines.ReplaceAllString(out, "\n\n"))
}

func extrairGrupoLimpo(re *regexp.Regexp, body string) string {
	m := re.FindStringSubmatch(body)
	if len(m) < 2 {
		return ""
	}
	return strings.TrimSpace(limparHTMLParaTexto(m[1]))
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func valorOuPadrao(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

func truncarTexto(s string, maxChars int) string {
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s
	}
	return string(runes[:maxChars]) + "\n\n[... conteúdo truncado por limite de tamanho ...]"
}
