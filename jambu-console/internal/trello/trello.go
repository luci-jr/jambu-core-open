package trello

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/luci-jr/jambu-console/internal/parser"
)

const defaultBaseURL = "https://api.trello.com/1"

// Config armazena as credenciais de acesso à API do Trello.
type Config struct {
	APIKey  string
	Token   string
	BoardID string
	BaseURL string
}

// SyncResult resume o resultado da sincronização com o Trello.
type SyncResult struct {
	Project  string `json:"project"`
	BoardID  string `json:"board_id"`
	BoardURL string `json:"board_url,omitempty"`
	Created  int    `json:"created"`
	Updated  int    `json:"updated"`
	Skipped  int    `json:"skipped"`
}

type trelloList struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type trelloLabel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type trelloCard struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Desc              string   `json:"desc"`
	IDList            string   `json:"idList"`
	IDAttachmentCover string   `json:"idAttachmentCover"`
	IDLabels          []string `json:"idLabels"`
}

type trelloBoard struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ShortURL string `json:"shortUrl"`
}

// LoadConfig carrega TRELLO_API_KEY, TRELLO_TOKEN e TRELLO_BOARD_ID do ambiente ou do .env em jambuDir.
func LoadConfig(jambuDir string) Config {
	cfg := Config{
		APIKey:  strings.TrimSpace(os.Getenv("TRELLO_API_KEY")),
		Token:   strings.TrimSpace(os.Getenv("TRELLO_TOKEN")),
		BoardID: strings.TrimSpace(os.Getenv("TRELLO_BOARD_ID")),
		BaseURL: defaultBaseURL,
	}

	if cfg.APIKey != "" && cfg.Token != "" && cfg.BoardID != "" {
		return cfg
	}

	envPath := filepath.Join(jambuDir, ".env")
	raw, err := os.ReadFile(envPath)
	if err != nil {
		return cfg
	}

	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		switch k {
		case "TRELLO_API_KEY":
			if cfg.APIKey == "" {
				cfg.APIKey = v
			}
		case "TRELLO_TOKEN":
			if cfg.Token == "" {
				cfg.Token = v
			}
		case "TRELLO_BOARD_ID":
			if cfg.BoardID == "" {
				cfg.BoardID = v
			}
		}
	}
	return cfg
}

// IsConfigured indica se todas as credenciais mínimas estão presentes.
func (c Config) IsConfigured() bool {
	return c.APIKey != "" && c.Token != "" && c.BoardID != ""
}

// Client encapsula chamadas HTTP para a REST API do Trello.
type Client struct {
	cfg  Config
	http *http.Client
}

// NewClient cria um cliente Trello configurado.
func NewClient(cfg Config) *Client {
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) doRequest(method, path string, form url.Values, out any) error {
	if !c.cfg.IsConfigured() {
		return fmt.Errorf("credenciais do Trello não configuradas no .env (TRELLO_API_KEY, TRELLO_TOKEN, TRELLO_BOARD_ID)")
	}

	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	fullURL := fmt.Sprintf("%s%s%skey=%s&token=%s",
		strings.TrimRight(c.cfg.BaseURL, "/"),
		path,
		sep,
		url.QueryEscape(c.cfg.APIKey),
		url.QueryEscape(c.cfg.Token),
	)

	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}

	req, err := http.NewRequest(method, fullURL, body)
	if err != nil {
		return err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("erro Trello HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	if out != nil && len(respBytes) > 0 {
		return json.Unmarshal(respBytes, out)
	}
	return nil
}

// SyncProjectToTrello sincroniza as tarefas de um projeto (ou "ALL") de tasks/todo.md para o quadro no Trello.
func SyncProjectToTrello(jambuDir, project string) (SyncResult, error) {
	cfg := LoadConfig(jambuDir)
	return SyncProjectWithConfig(jambuDir, project, cfg)
}

// SyncProjectWithConfig executa a sincronização usando uma Config explícita (útil para testes).
func SyncProjectWithConfig(jambuDir, project string, cfg Config) (SyncResult, error) {
	if strings.TrimSpace(project) == "" || strings.EqualFold(project, "GENERAL") {
		project = "MesaChef"
	}
	res := SyncResult{Project: project, BoardID: cfg.BoardID}

	client := NewClient(cfg)

	var board trelloBoard
	if err := client.doRequest(http.MethodGet, "/boards/"+url.PathEscape(cfg.BoardID)+"?fields=name,shortUrl", nil, &board); err != nil {
		return res, err
	}
	res.BoardURL = board.ShortURL

	var lists []trelloList
	if err := client.doRequest(http.MethodGet, "/boards/"+url.PathEscape(cfg.BoardID)+"/lists?fields=name,id", nil, &lists); err != nil {
		return res, err
	}
	if len(lists) == 0 {
		return res, fmt.Errorf("nenhuma lista encontrada no quadro %s", cfg.BoardID)
	}

	sectionToList := mapSectionsToLists(lists)

	var cards []trelloCard
	if err := client.doRequest(http.MethodGet, "/boards/"+url.PathEscape(cfg.BoardID)+"/cards?fields=name,desc,idList,idAttachmentCover,idLabels", nil, &cards); err != nil {
		return res, err
	}

	var labels []trelloLabel
	_ = client.doRequest(http.MethodGet, "/boards/"+url.PathEscape(cfg.BoardID)+"/labels?fields=name,color,id", nil, &labels)
	labelMap := client.ensureBoardLabels(cfg.BoardID, labels)

	// Arquiva placeholders padrão do template do Trello
	templatePlaceholders := map[string]bool{
		"[Exemplo de tarefa]": true,
		"[Tarefa concluída]":  true,
		"A Fazer":             true,
		"Em andamento":        true,
		"Revisão de código":   true,
		"Teste":               true,
		"Concluído":           true,
	}

	existingByTaskID := map[string]trelloCard{}
	var contextCard *trelloCard
	contextTitle := fmt.Sprintf("Project Context — %s", project)
	for _, card := range cards {
		if templatePlaceholders[strings.TrimSpace(card.Name)] {
			archiveForm := url.Values{}
			archiveForm.Set("closed", "true")
			_ = client.doRequest(http.MethodPut, "/cards/"+url.PathEscape(card.ID), archiveForm, nil)
			continue
		}
		if strings.Contains(card.Name, contextTitle) {
			cCopy := card
			contextCard = &cCopy
		}
		if tid := extractTaskID(card.Name); tid != "" {
			existingByTaskID[tid] = card
		}
	}

	// Garante o cartão de capa com o logotipo do projeto no topo do Backlog
	if backlogID, ok := sectionToList["backlog"]; ok {
		client.ensureProjectContextCard(jambuDir, project, backlogID, contextCard, labelMap)
	}

	tasksData, err := parser.ParseTasks(jambuDir)
	if err != nil {
		return res, err
	}

	sections := []struct {
		key   string
		items []parser.TaskItem
	}{
		{"backlog", tasksData.Backlog},
		{"todo", tasksData.ToDo},
		{"in_progress", tasksData.InProgress},
		{"homologacao", tasksData.Homologacao},
		{"done", tasksData.Done},
	}

	for _, sec := range sections {
		targetListID, ok := sectionToList[sec.key]
		if !ok {
			targetListID = lists[0].ID
		}

		for _, t := range sec.items {
			if !strings.EqualFold(project, "ALL") && !strings.EqualFold(t.Project, project) {
				continue
			}

			cardName := formatTrelloCardTitle(t, sec.key)
			cardDesc := buildCardDescription(t)
			desiredLabels := pickCardLabels(t, labelMap)

			if existing, found := existingByTaskID[strings.ToUpper(t.ID)]; found {
				needsCover := t.CoverURL != "" && existing.IDAttachmentCover == ""
				if existing.Name == cardName && existing.Desc == cardDesc && existing.IDList == targetListID && len(existing.IDLabels) > 0 && !needsCover {
					res.Skipped++
					continue
				}
				form := url.Values{}
				form.Set("name", cardName)
				form.Set("desc", cardDesc)
				form.Set("idList", targetListID)
				if len(desiredLabels) > 0 {
					form.Set("idLabels", strings.Join(desiredLabels, ","))
				}
				if err := client.doRequest(http.MethodPut, "/cards/"+url.PathEscape(existing.ID), form, nil); err != nil {
					return res, err
				}
				if needsCover {
					localImg := filepath.Join(jambuDir, strings.TrimPrefix(t.CoverURL, "/"))
					_ = client.uploadCardCover(existing.ID, localImg)
				}
				res.Updated++
			} else {
				form := url.Values{}
				form.Set("idList", targetListID)
				form.Set("name", cardName)
				form.Set("desc", cardDesc)
				if len(desiredLabels) > 0 {
					form.Set("idLabels", strings.Join(desiredLabels, ","))
				}
				var created trelloCard
				if err := client.doRequest(http.MethodPost, "/cards", form, &created); err != nil {
					return res, err
				}
				if t.CoverURL != "" && created.ID != "" {
					localImg := filepath.Join(jambuDir, strings.TrimPrefix(t.CoverURL, "/"))
					_ = client.uploadCardCover(created.ID, localImg)
				}
				res.Created++
			}
		}
	}

	return res, nil
}

func buildCardDescription(t parser.TaskItem) string {
	var parts []string
	if t.Project != "" {
		parts = append(parts, "**Projeto:** "+t.Project)
	}
	if t.Responsible != "" {
		parts = append(parts, "**Responsável:** "+t.Responsible)
	}
	if t.Context != "" {
		parts = append(parts, "**Contexto:**\n"+t.Context)
	}
	parts = append(parts, "_Sincronizado via Jambu Core Console_")
	return strings.Join(parts, "\n\n")
}

var reCardTaskID = regexp.MustCompile(`\[([A-Z0-9-]+)\]`)

func extractTaskID(cardName string) string {
	m := reCardTaskID.FindStringSubmatch(cardName)
	if len(m) < 2 {
		return ""
	}
	return strings.ToUpper(strings.TrimSpace(m[1]))
}

func formatTrelloCardTitle(t parser.TaskItem, section string) string {
	emoji := "📌"
	lower := strings.ToLower(t.Title + " " + t.ID)
	switch {
	case section == "done" || t.Completed:
		emoji = "✅"
	case strings.Contains(lower, "impress"):
		emoji = "🖨️"
	case strings.Contains(lower, "fiscal") || strings.Contains(lower, "nfc"):
		emoji = "🧾"
	case strings.Contains(lower, "frontend") || strings.Contains(lower, "angular"):
		emoji = "🎨"
	case strings.Contains(lower, "binary") || strings.Contains(lower, "build"):
		emoji = "📦"
	case strings.Contains(lower, "transfer"):
		emoji = "🔄"
	}
	return fmt.Sprintf("%s %s [%s]", emoji, t.Title, t.ID)
}

func (c *Client) ensureBoardLabels(boardID string, existing []trelloLabel) map[string]string {
	desired := []struct {
		key   string
		name  string
		color string
	}{
		{"mesachef", "🍽️ MesaChef", "orange"},
		{"backend", "⚙️ Backend Go", "blue"},
		{"frontend", "🎨 Frontend Angular", "purple"},
		{"infra", "📦 Build & Infra", "green"},
	}

	byName := map[string]string{}
	for _, l := range existing {
		if l.Name != "" {
			byName[strings.ToLower(strings.TrimSpace(l.Name))] = l.ID
		}
	}

	out := map[string]string{}
	for _, d := range desired {
		if id, ok := byName[strings.ToLower(d.name)]; ok {
			out[d.key] = id
			continue
		}
		form := url.Values{}
		form.Set("name", d.name)
		form.Set("color", d.color)
		form.Set("idBoard", boardID)
		var created trelloLabel
		if err := c.doRequest(http.MethodPost, "/labels", form, &created); err == nil && created.ID != "" {
			out[d.key] = created.ID
		}
	}
	return out
}

func pickCardLabels(t parser.TaskItem, labelMap map[string]string) []string {
	var ids []string
	if strings.EqualFold(t.Project, "MesaChef") {
		if id, ok := labelMap["mesachef"]; ok {
			ids = append(ids, id)
		}
	}
	resp := strings.ToLower(t.Responsible)
	switch {
	case strings.Contains(resp, "backend"):
		if id, ok := labelMap["backend"]; ok {
			ids = append(ids, id)
		}
	case strings.Contains(resp, "frontend"):
		if id, ok := labelMap["frontend"]; ok {
			ids = append(ids, id)
		}
	case strings.Contains(resp, "sysops"):
		if id, ok := labelMap["infra"]; ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func (c *Client) ensureProjectContextCard(jambuDir, project, backlogListID string, existing *trelloCard, labelMap map[string]string) {
	title := fmt.Sprintf("🍽️ Project Context — %s", project)
	desc := fmt.Sprintf("**Projeto:** %s\n**Stack:** Go 1.22+ • Angular 22 LTS • SQLite WAL (Offline-First)\n\nCartão âncora do projeto sincronizado automaticamente pelo Jambu Core Console.", project)

	var cardID string
	if existing != nil {
		cardID = existing.ID
		if existing.IDAttachmentCover != "" {
			return
		}
	} else {
		form := url.Values{}
		form.Set("idList", backlogListID)
		form.Set("name", title)
		form.Set("desc", desc)
		form.Set("pos", "top")
		if id, ok := labelMap["mesachef"]; ok {
			form.Set("idLabels", id)
		}
		var created trelloCard
		if err := c.doRequest(http.MethodPost, "/cards", form, &created); err != nil || created.ID == "" {
			return
		}
		cardID = created.ID
	}

	logoPath := filepath.Join(jambuDir, "jambu-console", "web", "assets", "projects", "mesachef.png")
	if strings.EqualFold(project, "MesaChef") {
		if _, err := os.Stat(logoPath); err == nil {
			_ = c.uploadCardCover(cardID, logoPath)
		}
	}
}

func (c *Client) uploadCardCover(cardID, filePath string) error {
	fileBytes, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	_ = writer.WriteField("setCover", "true")
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return err
	}
	if _, err := part.Write(fileBytes); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	fullURL := fmt.Sprintf("%s/cards/%s/attachments?key=%s&token=%s",
		strings.TrimRight(c.cfg.BaseURL, "/"),
		url.PathEscape(cardID),
		url.QueryEscape(c.cfg.APIKey),
		url.QueryEscape(c.cfg.Token),
	)
	req, err := http.NewRequest(http.MethodPost, fullURL, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("falha ao enviar capa HTTP %d", resp.StatusCode)
	}
	return nil
}

func mapSectionsToLists(lists []trelloList) map[string]string {
	m := map[string]string{}
	for _, l := range lists {
		lower := strings.ToLower(l.Name)
		switch {
		case strings.Contains(lower, "backlog"):
			m["backlog"] = l.ID
		case strings.Contains(lower, "fazer") || strings.Contains(lower, "to do"):
			m["todo"] = l.ID
		case strings.Contains(lower, "andamento") || strings.Contains(lower, "doing"):
			m["in_progress"] = l.ID
		case strings.Contains(lower, "homologa") || strings.Contains(lower, "review"):
			m["homologacao"] = l.ID
		case strings.Contains(lower, "conclu") || strings.Contains(lower, "done"):
			m["done"] = l.ID
		}
	}
	return m
}
