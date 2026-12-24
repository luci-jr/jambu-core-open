package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/luci-jr/jambu-console/internal/auth"
	"github.com/luci-jr/jambu-console/internal/bridge"
	"github.com/luci-jr/jambu-console/internal/parser"
	"github.com/luci-jr/jambu-console/internal/sync"
	"github.com/luci-jr/jambu-console/internal/terminal"
	"github.com/luci-jr/jambu-console/internal/trello"
	"github.com/luci-jr/jambu-console/internal/updater"
)

var ConsoleVersion = "3.4.3"

//go:embed web/*
var webFS embed.FS

func determineJambuDir() string {
	if env := strings.TrimSpace(os.Getenv("JAMBU_DIR")); env != "" {
		return env
	}
	if _, err := os.Stat("/jambu-core/tasks/todo.md"); err == nil {
		return "/jambu-core"
	}
	if _, err := os.Stat("/jambu/tasks/todo.md"); err == nil {
		return "/jambu"
	}
	if _, err := os.Stat("tasks/todo.md"); err == nil {
		if abs, err := filepath.Abs("."); err == nil {
			return abs
		}
		return "."
	}
	parentDir := filepath.Join("..")
	if _, err := os.Stat(filepath.Join(parentDir, "tasks", "todo.md")); err == nil {
		if abs, err := filepath.Abs(parentDir); err == nil {
			return abs
		}
		return parentDir
	}
	if home, err := os.UserHomeDir(); err == nil {
		defaultRepo := filepath.Join(home, "Documentos", "GitHub", "projetos", "jambu-core")
		if _, err := os.Stat(filepath.Join(defaultRepo, "tasks", "todo.md")); err == nil {
			return defaultRepo
		}
	}
	if abs, err := filepath.Abs("."); err == nil {
		return abs
	}
	return "."
}

func jsonResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Erro ao serializar JSON: %v", err)
	}
}

// authMgr concentra senha mestra, sessões e limite de tentativas (internal/auth).
var authMgr *auth.Manager

// consolePrivado, quando CONSOLE_PRIVATE=true, exige login até na telemetria e grafo.
// Por padrão (false), o visitante vê apenas a vitrine de telemetria/grafo (somente leitura),
// enquanto Kanban, Vault, Terminal, WhatsApp, Conteúdo e toda escrita exigem autenticação (requireAuth).
var consolePrivado = os.Getenv("CONSOLE_PRIVATE") == "true"

func isAuthorized(r *http.Request) bool {
	return authMgr.Authorized(r)
}

func naoAutorizado(w http.ResponseWriter) {
	jsonResponse(w, map[string]interface{}{
		"ok":    false,
		"error": "Acesso não autorizado. Faça login com a Chave Mestra do Jambu Core para acessar este recurso.",
		"code":  "UNAUTHORIZED",
	}, http.StatusUnauthorized)
}

// requireAuth protege rotas confidenciais (Kanban, Vault, Terminal, WhatsApp, Conteúdo, Escrita)
func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isAuthorized(r) {
			naoAutorizado(w)
			return
		}
		next(w, r)
	}
}

// requireAuthHandler aplica requireAuth a http.Handler (ex.: anexos e mídia).
func requireAuthHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isAuthorized(r) {
			naoAutorizado(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// authMiddleware cobre as rotas de leitura: públicas por padrão (modo
// visitante), protegidas quando CONSOLE_PRIVATE=true.
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if consolePrivado && !isAuthorized(r) {
			naoAutorizado(w)
			return
		}
		next(w, r)
	}
}

// protegerSePrivado aplica a mesma regra a handlers de arquivos estáticos.
func protegerSePrivado(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if consolePrivado && !isAuthorized(r) {
			naoAutorizado(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// nomeAdmin é o nome mostrado para o usuário autenticado (CONSOLE_USER).
func nomeAdmin() string {
	if u := strings.TrimSpace(os.Getenv("CONSOLE_USER")); u != "" {
		return u
	}
	return "admin"
}

func main() {
	jambuDir := determineJambuDir()
	syncer := sync.NewSyncer(jambuDir)
	port := os.Getenv("CONSOLE_PORT")
	if port == "" {
		port = os.Getenv("PORT")
	}
	if port == "" {
		port = "8090"
	}

	var senhaGerada string
	var errAuth error
	authMgr, senhaGerada, errAuth = auth.New(jambuDir)
	if errAuth != nil {
		log.Fatalf("Falha ao inicializar a autenticação: %v", errAuth)
	}
	if senhaGerada != "" {
		log.Printf("🔐 [JAMBU AUTH] Nenhuma senha configurada. Senha mestra gerada para esta instalação: %s", senhaGerada)
		log.Printf("🔐 [JAMBU AUTH] Guarde-a agora. Para definir a sua, use CONSOLE_PASSWORD ou o arquivo .console_pass.")
	}
	if authMgr.NoAuth() {
		log.Printf("⚠️ [JAMBU AUTH] CONSOLE_NO_AUTH=true: console SEM autenticação. Use apenas em localhost.")
	}

	log.Printf("🌌 [JAMBU CORE CONSOLE] Inicializando servidor web em Go...")
	log.Printf("📂 [JAMBU CORE DIR] Diretório de governança: %s", jambuDir)

	mux := http.NewServeMux()

	// Sub-sistema de arquivos embutido para /web
	staticFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatalf("Falha ao carregar assets embutidos: %v", err)
	}

	// Servir HTML e estáticos com blindagem anti-cache para atualizações imediatas
	fileServer := http.FileServer(http.FS(staticFS))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".html") || strings.HasSuffix(r.URL.Path, ".css") || strings.HasSuffix(r.URL.Path, ".js") || strings.HasSuffix(r.URL.Path, ".ico") || strings.HasSuffix(r.URL.Path, ".png") || strings.HasSuffix(r.URL.Path, ".jpg") || strings.HasSuffix(r.URL.Path, ".jpeg") || r.URL.Path == "/" {
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}
		fileServer.ServeHTTP(w, r)
	})

	// Healthcheck
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		jsonResponse(w, map[string]interface{}{
			"status":    "ok",
			"timestamp": time.Now().Format(time.RFC3339),
			"version":   ConsoleVersion,
		}, http.StatusOK)
	})

	// API: Status do Sistema e Squad
	mux.HandleFunc("GET /api/status", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		status := parser.GetSystemStatus(jambuDir)
		status.ConsoleVersion = ConsoleVersion
		jsonResponse(w, status, http.StatusOK)
	}))

	// API: Tarefas (todo.md)
	mux.HandleFunc("GET /api/tasks", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		tasks, err := parser.ParseTasks(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao ler tarefas: %v", err)}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, tasks, http.StatusOK)
	}))

	// API: Lições Aprendidas (lessons.md)
	mux.HandleFunc("GET /api/lessons", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		lessons, err := parser.ParseLessons(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao ler lições: %v", err)}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, lessons, http.StatusOK)
	}))

	// API: Listar ADRs
	mux.HandleFunc("GET /api/adrs", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		adrs, err := parser.ListADRs(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao listar ADRs: %v", err)}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, adrs, http.StatusOK)
	}))

	// API: Conteúdo de ADR específico
	mux.HandleFunc("GET /api/adrs/{filename}", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		filename := r.PathValue("filename")
		content, err := parser.GetADRContent(jambuDir, filename)
		if err != nil {
			jsonResponse(w, map[string]string{"error": "ADR não encontrado"}, http.StatusNotFound)
			return
		}
		jsonResponse(w, map[string]string{
			"filename": filename,
			"content":  content,
		}, http.StatusOK)
	}))

	// API: Grafo Neural do Lucy (Nós e Sinapses do Orquestrador)
	mux.HandleFunc("GET /api/graph", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		graph, err := parser.BuildGraphData(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao gerar grafo: %v", err)}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, graph, http.StatusOK)
	}))
	mux.HandleFunc("GET /api/grafo", authMiddleware(func(w http.ResponseWriter, r *http.Request) {
		graph, err := parser.BuildGraphData(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao gerar grafo: %v", err)}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, graph, http.StatusOK)
	}))

	// API: Memória Bi-Temporal e Fila de Conflitos (ADR 0011)
	mux.HandleFunc("GET /api/facts", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		facts, err := parser.ListFacts(jambuDir, q.Get("subject"), q.Get("predicate"), q.Get("as_of"), q.Get("status"))
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusBadRequest)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "facts": facts}, http.StatusOK)
	}))
	mux.HandleFunc("GET /api/facts/conflicts", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		conflicts, err := parser.ListFactConflicts(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "conflicts": conflicts}, http.StatusOK)
	}))
	mux.HandleFunc("POST /api/facts/resolve", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID   string `json:"id"`
			Acao string `json:"acao"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		msg, err := parser.ResolveFactConflict(jambuDir, payload.ID, payload.Acao, nomeAdmin())
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusBadRequest)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "message": msg}, http.StatusOK)
	}))

	// 🔐 Módulo 0: Autenticação & Sessão do Console
	mux.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		cliente := auth.ClientKey(r)
		if bloqueado, resta := authMgr.Locked(cliente); bloqueado {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(resta.Seconds())+1))
			jsonResponse(w, map[string]interface{}{
				"ok":    false,
				"error": "Muitas tentativas. Aguarde um minuto e tente de novo.",
			}, http.StatusTooManyRequests)
			return
		}

		var payload struct {
			Password string `json:"password"`
			Token    string `json:"token"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload)
		provided := strings.TrimSpace(payload.Password)
		if provided == "" {
			provided = strings.TrimSpace(payload.Token)
		}
		if !authMgr.CheckPassword(provided) {
			authMgr.RecordFailure(cliente)
			jsonResponse(w, map[string]interface{}{
				"ok":    false,
				"error": "Chave Mestra ou Senha incorreta.",
			}, http.StatusUnauthorized)
			return
		}
		authMgr.RecordSuccess(cliente)

		// O navegador recebe um token de sessão aleatório, nunca a senha.
		sessao, err := authMgr.NewSession()
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Falha ao criar sessão."}, http.StatusInternalServerError)
			return
		}
		auth.SetCookie(w, r, sessao)

		jsonResponse(w, map[string]interface{}{
			"ok":    true,
			"token": sessao,
			"user":  nomeAdmin(),
			"role":  "admin",
		}, http.StatusOK)
	})

	// 🔐 Módulo 0.1: Login via Google OAuth 2.0 nativo (ou Traefik ForwardAuth opcional).
	googleOAuth := auth.NewGoogleOAuthFromEnv()
	mux.HandleFunc("GET /auth/google", func(w http.ResponseWriter, r *http.Request) {
		if googleOAuth.Enabled() {
			googleOAuth.HandleStart(w, r)
			return
		}
		if os.Getenv("CONSOLE_FORWARD_AUTH") != "true" || strings.TrimSpace(r.Header.Get("X-Forwarded-User")) == "" {
			http.NotFound(w, r)
			return
		}
		sessao, err := authMgr.NewSession()
		if err != nil {
			http.Error(w, "Falha ao criar sessão", http.StatusInternalServerError)
			return
		}
		auth.SetCookie(w, r, sessao)
		http.Redirect(w, r, "/?auth=google_success", http.StatusTemporaryRedirect)
	})
	mux.HandleFunc("GET /auth/google/callback", googleOAuth.HandleCallback(authMgr))

	mux.HandleFunc("GET /api/auth/status", func(w http.ResponseWriter, r *http.Request) {
		isNoAuth := authMgr.NoAuthForRequest(r)
		autenticado := isAuthorized(r)
		role := "guest"
		name := "Visitante"
		token := ""
		if autenticado {
			role = "admin"
			name = nomeAdmin()
			// Devolve apenas o token de sessão que o próprio cliente apresentou.
			token = authMgr.SessionToken(r)
		}
		jsonResponse(w, map[string]interface{}{
			"authenticated":       autenticado,
			"no_auth_mode":        isNoAuth,
			"private_mode":        consolePrivado,
			"google_auth_enabled": googleOAuth.Enabled() || os.Getenv("CONSOLE_FORWARD_AUTH") == "true",
			"token":               token,
			"user":                map[string]interface{}{"name": name, "role": role},
		}, http.StatusOK)
	})

	// 🔐 Módulo 0.2: Logout Global do Console e ForwardAuth
	logoutHandler := func(w http.ResponseWriter, r *http.Request) {
		authMgr.DropSession(auth.TokenFromRequest(r))
		epoch := time.Unix(0, 0)
		dominios := []string{""}
		if d := strings.TrimSpace(os.Getenv("CONSOLE_COOKIE_DOMAIN")); d != "" {
			dominios = append(dominios, d, "."+strings.TrimPrefix(d, "."))
		}
		for _, domain := range dominios {
			http.SetCookie(w, &http.Cookie{
				Name:     auth.CookieName,
				Value:    "",
				Path:     "/",
				Domain:   domain,
				HttpOnly: true,
				MaxAge:   -1,
				Expires:  epoch,
			})
			for _, nome := range []string{"_forward_auth", "_forward_auth_csrf"} {
				http.SetCookie(w, &http.Cookie{
					Name:     nome,
					Value:    "",
					Path:     "/",
					Domain:   domain,
					HttpOnly: true,
					Secure:   true,
					SameSite: http.SameSiteLaxMode,
					MaxAge:   -1,
					Expires:  epoch,
				})
			}
		}
		if r.Method == http.MethodPost {
			jsonResponse(w, map[string]interface{}{"ok": true}, http.StatusOK)
			return
		}
		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
	}
	mux.HandleFunc("POST /api/auth/logout", logoutHandler)
	mux.HandleFunc("GET /auth/logout", logoutHandler)

	// API: Alteração Segura de Senha Mestra
	mux.HandleFunc("POST /api/auth/change-password", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&payload); err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if !authMgr.CheckPassword(payload.CurrentPassword) {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Senha atual incorreta."}, http.StatusUnauthorized)
			return
		}
		if err := authMgr.SetPassword(payload.NewPassword); err != nil {
			if err == auth.ErrSenhaFraca {
				jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusBadRequest)
				return
			}
			jsonResponse(w, map[string]interface{}{"ok": false, "error": fmt.Sprintf("Erro ao salvar senha no disco: %v", err)}, http.StatusInternalServerError)
			return
		}

		// A troca derruba todas as sessões; esta continua com um token novo.
		sessao, err := authMgr.NewSession()
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": "Senha alterada, mas falhou ao recriar a sessão. Faça login de novo."}, http.StatusInternalServerError)
			return
		}
		auth.SetCookie(w, r, sessao)

		jsonResponse(w, map[string]interface{}{"ok": true, "token": sessao, "message": "Senha mestra alterada com sucesso!"}, http.StatusOK)
	}))

	// API: Leitura Segura de Documento Markdown do Jambu (Restrito)
	mux.HandleFunc("GET /api/file", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		relPath := r.URL.Query().Get("path")
		if relPath == "" {
			jsonResponse(w, map[string]string{"error": "Parâmetro path obrigatório"}, http.StatusBadRequest)
			return
		}
		content, err := parser.GetFileContent(jambuDir, relPath)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao ler arquivo: %v", err)}, http.StatusNotFound)
			return
		}
		jsonResponse(w, map[string]string{
			"path":    relPath,
			"content": content,
		}, http.StatusOK)
	}))

	// 🧠 Módulo Segundo Cérebro (Vault): Árvore de Arquivos (Restrito)
	mux.HandleFunc("GET /api/tree", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		tree, err := parser.BuildVaultTree(jambuDir)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, tree, http.StatusOK)
	}))

	// 🧠 Módulo Segundo Cérebro (Vault): Salvar Arquivo (Restrito)
	mux.HandleFunc("POST /api/file", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido: " + err.Error()}, http.StatusBadRequest)
			return
		}
		if payload.Path == "" {
			jsonResponse(w, map[string]string{"error": "Parâmetro path obrigatório"}, http.StatusBadRequest)
			return
		}
		if err := parser.SaveFileContent(jambuDir, payload.Path, payload.Content); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(vault): alteração no arquivo " + payload.Path)
		jsonResponse(w, map[string]interface{}{"ok": true, "path": payload.Path, "saved_at": time.Now().Format(time.RFC3339)}, http.StatusOK)
	}))

	// 🧠 Módulo Segundo Cérebro (Vault): Criar Nova Nota (Restrito)
	mux.HandleFunc("POST /api/file/new", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if payload.Path == "" {
			jsonResponse(w, map[string]string{"error": "Nome/caminho do arquivo obrigatório"}, http.StatusBadRequest)
			return
		}
		if err := parser.CreateNewNote(jambuDir, payload.Path, payload.Content); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		syncer.AutoSyncAsync("sync(vault): nova nota " + payload.Path)
		jsonResponse(w, map[string]interface{}{"ok": true, "path": payload.Path}, http.StatusOK)
	}))

	// 🗑️ Módulo Segundo Cérebro (Vault): Mover Arquivo para Lixeira Segura (Restrito)
	mux.HandleFunc("POST /api/file/delete", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if payload.Path == "" {
			jsonResponse(w, map[string]string{"error": "Parâmetro path obrigatório"}, http.StatusBadRequest)
			return
		}
		trashRelPath, err := parser.DeleteFileSecurely(jambuDir, payload.Path)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		syncer.AutoSyncAsync("sync(vault): exclusão de nota " + payload.Path)
		jsonResponse(w, map[string]interface{}{
			"ok":         true,
			"message":    "Arquivo movido para a Lixeira com sucesso",
			"path":       payload.Path,
			"trash_path": trashRelPath,
		}, http.StatusOK)
	}))

	// 📋 Módulo Tarefas: Alternar Checkbox [ ] <-> [x] (Restrito)
	mux.HandleFunc("POST /api/tasks/toggle", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if payload.ID == "" {
			jsonResponse(w, map[string]string{"error": "ID da tarefa obrigatório"}, http.StatusBadRequest)
			return
		}
		completed, err := parser.ToggleTask(jambuDir, payload.ID)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): alternada tarefa " + payload.ID)
		jsonResponse(w, map[string]interface{}{"ok": true, "id": payload.ID, "completed": completed}, http.StatusOK)
	}))

	// 📋 Módulo Tarefas: Criar Nova Tarefa (Restrito)
	mux.HandleFunc("POST /api/tasks", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Project     string `json:"project"`
			Context     string `json:"context"`
			Responsible string `json:"responsible"`
			Section     string `json:"section"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(payload.Title) == "" {
			jsonResponse(w, map[string]string{"error": "Título da tarefa obrigatório"}, http.StatusBadRequest)
			return
		}
		item := parser.TaskItem{
			ID:          payload.ID,
			Title:       payload.Title,
			Project:     payload.Project,
			Context:     payload.Context,
			Responsible: payload.Responsible,
		}
		created, err := parser.CreateTask(jambuDir, item, payload.Section)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): criada tarefa " + created.ID)
		jsonResponse(w, map[string]interface{}{"ok": true, "task": created}, http.StatusCreated)
	}))

	// 📋 Módulo Tarefas: Mover Tarefa entre Colunas (Drag & Drop) (Restrito)
	mux.HandleFunc("POST /api/tasks/move", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID      string `json:"id"`
			Section string `json:"section"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(payload.ID) == "" || strings.TrimSpace(payload.Section) == "" {
			jsonResponse(w, map[string]string{"error": "ID e Section são obrigatórios"}, http.StatusBadRequest)
			return
		}
		if err := parser.MoveTask(jambuDir, payload.ID, payload.Section); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		syncer.AutoSyncAsync(fmt.Sprintf("sync(tasks): movida tarefa %s para %s", payload.ID, payload.Section))
		jsonResponse(w, map[string]interface{}{"ok": true, "id": payload.ID, "section": payload.Section}, http.StatusOK)
	}))

	// 📋 Módulo Tarefas: Mover Tarefas em Lote (Salvar Alterações) (Restrito)
	mux.HandleFunc("POST /api/tasks/move-batch", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Moves []struct {
				ID      string `json:"id"`
				Section string `json:"section"`
			} `json:"moves"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if len(payload.Moves) == 0 {
			jsonResponse(w, map[string]interface{}{"ok": true, "count": 0}, http.StatusOK)
			return
		}
		for _, m := range payload.Moves {
			mID := strings.TrimSpace(m.ID)
			mSec := strings.TrimSpace(m.Section)
			if mID == "" || mSec == "" {
				continue
			}
			if err := parser.MoveTask(jambuDir, mID, mSec); err != nil {
				jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao mover tarefa %s: %v", mID, err)}, http.StatusBadRequest)
				return
			}
		}
		if len(payload.Moves) == 1 {
			syncer.AutoSyncAsync(fmt.Sprintf("sync(tasks): movida tarefa %s para %s", payload.Moves[0].ID, payload.Moves[0].Section))
		} else {
			syncer.AutoSyncAsync(fmt.Sprintf("sync(tasks): salvas alterações de %d tarefas no kanban", len(payload.Moves)))
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "count": len(payload.Moves)}, http.StatusOK)
	}))

	// 📋 Módulo Tarefas: Atualizar Tarefa (Restrito)
	mux.HandleFunc("PUT /api/tasks", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Project     string `json:"project"`
			Context     string `json:"context"`
			Responsible string `json:"responsible"`
			Section     string `json:"section"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(payload.ID) == "" {
			jsonResponse(w, map[string]string{"error": "ID da tarefa é obrigatório"}, http.StatusBadRequest)
			return
		}
		item := parser.TaskItem{
			ID:          payload.ID,
			Title:       payload.Title,
			Project:     payload.Project,
			Context:     payload.Context,
			Responsible: payload.Responsible,
		}
		if err := parser.UpdateTask(jambuDir, item, payload.Section); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): atualizada tarefa " + payload.ID)
		jsonResponse(w, map[string]interface{}{"ok": true, "id": payload.ID}, http.StatusOK)
	}))

	// 📋 Módulo Tarefas: Deletar Tarefa (Restrito)
	mux.HandleFunc("DELETE /api/tasks", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		taskID := strings.TrimSpace(r.URL.Query().Get("id"))
		if taskID == "" {
			var payload struct {
				ID string `json:"id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
				taskID = strings.TrimSpace(payload.ID)
			}
		}
		if taskID == "" {
			jsonResponse(w, map[string]string{"error": "ID da tarefa obrigatório"}, http.StatusBadRequest)
			return
		}
		if err := parser.DeleteTask(jambuDir, taskID); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): excluída tarefa " + taskID)
		jsonResponse(w, map[string]interface{}{"ok": true, "id": taskID}, http.StatusOK)
	}))

	// 🗂️ Integração Trello: Status e Sincronização de Projeto
	mux.HandleFunc("GET /api/trello/status", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		cfg := trello.LoadConfig(jambuDir)
		jsonResponse(w, map[string]interface{}{
			"configured": cfg.IsConfigured(),
			"board_id":   cfg.BoardID,
		}, http.StatusOK)
	}))

	mux.HandleFunc("POST /api/trello/sync", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Project string `json:"project"`
		}
		_ = json.NewDecoder(r.Body).Decode(&payload)
		res, err := trello.SyncProjectToTrello(jambuDir, payload.Project)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "result": res}, http.StatusOK)
	}))

	// 📎 Servidor de Anexos do Kanban (Modo Detalhes do Card)
	tasksAttDir := filepath.Join(jambuDir, "tasks", "attachments")
	_ = os.MkdirAll(tasksAttDir, 0755)
	mux.Handle("GET /tasks/attachments/", requireAuthHandler(http.StripPrefix("/tasks/attachments/", http.FileServer(http.Dir(tasksAttDir)))))

	// 📋 Módulo Tarefas: Obter Detalhes do Card
	mux.HandleFunc("GET /api/tasks/details", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		taskID := strings.TrimSpace(r.URL.Query().Get("id"))
		if taskID == "" {
			jsonResponse(w, map[string]string{"error": "ID da tarefa obrigatório"}, http.StatusBadRequest)
			return
		}
		details, err := parser.GetTaskDetails(jambuDir, taskID)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, details, http.StatusOK)
	}))

	// 📦 Módulo Tarefas: Exportar Quadro (.json, .csv, .txt, .md)
	mux.HandleFunc("GET /api/tasks/export", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
		dateStr := time.Now().Format("2006-01-02")

		switch format {
		case "csv":
			data, err := parser.ExportTasksCSV(jambuDir)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"jambu_kanban_%s.csv\"", dateStr))
			w.Write(data)
		case "md":
			data, err := parser.ExportTasksMD(jambuDir)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"jambu_kanban_%s.md\"", dateStr))
			w.Write(data)
		case "txt":
			data, err := parser.ExportTasksTXT(jambuDir)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"jambu_kanban_%s.txt\"", dateStr))
			w.Write(data)
		default: // "json"
			data, err := parser.ExportTasksJSON(jambuDir)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"jambu_kanban_%s.json\"", dateStr))
			w.Write(data)
		}
	}))

	// 📋 Módulo Tarefas: Atualizar Detalhes do Card (Restrito)
	mux.HandleFunc("POST /api/tasks/details", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload parser.TaskDetails
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(payload.ID) == "" {
			jsonResponse(w, map[string]string{"error": "ID da tarefa é obrigatório"}, http.StatusBadRequest)
			return
		}
		if err := parser.SaveTaskDetails(jambuDir, &payload); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): atualizados detalhes do card " + payload.ID)
		jsonResponse(w, map[string]interface{}{"ok": true, "id": payload.ID}, http.StatusOK)
	}))

	// 💬 Módulo Tarefas: Adicionar Comentário no Card (Restrito)
	mux.HandleFunc("POST /api/tasks/comment", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID     string `json:"id"`
			Author string `json:"author"`
			Avatar string `json:"avatar"`
			Text   string `json:"text"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(payload.ID) == "" || strings.TrimSpace(payload.Text) == "" {
			jsonResponse(w, map[string]string{"error": "ID e texto do comentário são obrigatórios"}, http.StatusBadRequest)
			return
		}
		comment, err := parser.AddComment(jambuDir, payload.ID, payload.Author, payload.Avatar, payload.Text)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): novo comentário no card " + payload.ID)
		jsonResponse(w, map[string]interface{}{"ok": true, "comment": comment}, http.StatusCreated)
	}))

	// 💬 Módulo Tarefas: Excluir Comentário do Card (Restrito)
	mux.HandleFunc("DELETE /api/tasks/comment", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		taskID := strings.TrimSpace(r.URL.Query().Get("id"))
		commentID := strings.TrimSpace(r.URL.Query().Get("comment_id"))
		if taskID == "" || commentID == "" {
			jsonResponse(w, map[string]string{"error": "ID e comment_id são obrigatórios"}, http.StatusBadRequest)
			return
		}
		if err := parser.DeleteComment(jambuDir, taskID, commentID); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): comentário excluído no card " + taskID)
		jsonResponse(w, map[string]interface{}{"ok": true}, http.StatusOK)
	}))

	// 🔗 Módulo Tarefas: Adicionar Link no Card (Restrito)
	mux.HandleFunc("POST /api/tasks/link", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			URL   string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(payload.ID) == "" || strings.TrimSpace(payload.URL) == "" {
			jsonResponse(w, map[string]string{"error": "ID e URL do link são obrigatórios"}, http.StatusBadRequest)
			return
		}
		link, err := parser.AddLink(jambuDir, payload.ID, payload.Title, payload.URL)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): novo link no card " + payload.ID)
		jsonResponse(w, map[string]interface{}{"ok": true, "link": link}, http.StatusCreated)
	}))

	// 🔗 Módulo Tarefas: Excluir Link do Card (Restrito)
	mux.HandleFunc("DELETE /api/tasks/link", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		taskID := strings.TrimSpace(r.URL.Query().Get("id"))
		linkID := strings.TrimSpace(r.URL.Query().Get("link_id"))
		if taskID == "" || linkID == "" {
			jsonResponse(w, map[string]string{"error": "ID e link_id são obrigatórios"}, http.StatusBadRequest)
			return
		}
		if err := parser.DeleteLink(jambuDir, taskID, linkID); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): link excluído no card " + taskID)
		jsonResponse(w, map[string]interface{}{"ok": true}, http.StatusOK)
	}))

	// 📎 Módulo Tarefas: Upload de Arquivo no Card (Restrito)
	mux.HandleFunc("POST /api/tasks/upload", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(50 << 20); err != nil {
			jsonResponse(w, map[string]string{"error": "Arquivo excede o limite permitido (50MB)"}, http.StatusBadRequest)
			return
		}
		taskID := strings.TrimSpace(r.FormValue("id"))
		if taskID == "" {
			jsonResponse(w, map[string]string{"error": "ID da tarefa é obrigatório"}, http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			jsonResponse(w, map[string]string{"error": "Nenhum arquivo enviado"}, http.StatusBadRequest)
			return
		}
		defer file.Close()

		attDir := parser.GetTaskAttachmentsDir(jambuDir, taskID)
		cleanFileName := filepath.Base(header.Filename)
		dstPath := filepath.Join(attDir, cleanFileName)
		dst, err := os.Create(dstPath)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao criar arquivo: %v", err)}, http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		sizeBytes, err := io.Copy(dst, file)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao salvar arquivo: %v", err)}, http.StatusInternalServerError)
			return
		}

		sizeStr := fmt.Sprintf("%d KB", sizeBytes/1024)
		if sizeBytes >= 1024*1024 {
			sizeStr = fmt.Sprintf("%.1f MB", float64(sizeBytes)/(1024*1024))
		}
		relPath := filepath.ToSlash(filepath.Join("tasks", "attachments", taskID, cleanFileName))
		mimeType := header.Header.Get("Content-Type")

		att, err := parser.AddAttachment(jambuDir, taskID, cleanFileName, relPath, sizeStr, mimeType)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): anexo enviado para " + taskID)
		jsonResponse(w, map[string]interface{}{"ok": true, "attachment": att}, http.StatusCreated)
	}))

	// 📎 Módulo Tarefas: Excluir Anexo do Card (Restrito)
	mux.HandleFunc("DELETE /api/tasks/attachment", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		taskID := strings.TrimSpace(r.URL.Query().Get("id"))
		attID := strings.TrimSpace(r.URL.Query().Get("attachment_id"))
		if taskID == "" || attID == "" {
			jsonResponse(w, map[string]string{"error": "ID e attachment_id são obrigatórios"}, http.StatusBadRequest)
			return
		}
		if err := parser.DeleteAttachment(jambuDir, taskID, attID); err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		syncer.AutoSyncAsync("sync(tasks): anexo excluído no card " + taskID)
		jsonResponse(w, map[string]interface{}{"ok": true}, http.StatusOK)
	}))

	// 🔍 Módulo Segundo Cérebro (Vault): Busca Global em Texto (Restrito)
	mux.HandleFunc("GET /api/search", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		if query == "" {
			jsonResponse(w, []parser.SearchResult{}, http.StatusOK)
			return
		}
		results, err := parser.SearchVault(jambuDir, query)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, results, http.StatusOK)
	}))

	// 📱 Módulo 1: Ponte de Execução Headless WhatsApp ↔ Motor de IA
	bridgeHandler := bridge.NewBridge(jambuDir)
	mux.HandleFunc("POST /api/ponte/whatsapp", bridgeHandler.HandleWhatsApp)
	mux.HandleFunc("POST /api/ponte/whatsapp/send-real", requireAuth(bridgeHandler.HandleSendReal))
	mux.HandleFunc("POST /api/ponte/whatsapp/ask-and-send", requireAuth(bridgeHandler.HandleAskAndSend))
	mux.HandleFunc("GET /api/ponte/status", requireAuth(bridgeHandler.HandleStatus))
	mux.HandleFunc("POST /api/ponte/whatsapp/qrcode", requireAuth(bridgeHandler.HandleWhatsAppQR))
	mux.HandleFunc("GET /api/ponte/sessions", requireAuth(bridgeHandler.HandleSessions))
	mux.HandleFunc("GET /api/ponte/config", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		cfgPath := filepath.Clean(filepath.Join(jambuDir, "agentes", "whatsapp_config.json"))
		cfg := map[string]interface{}{
			"allow_list":     []string{},
			"self_chat_only": false,
		}
		if raw, err := os.ReadFile(cfgPath); err == nil {
			_ = json.Unmarshal(raw, &cfg)
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "config": cfg}, http.StatusOK)
	}))
	mux.HandleFunc("POST /api/ponte/config", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			AllowList    []string `json:"allow_list"`
			SelfChatOnly bool     `json:"self_chat_only"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 16*1024)).Decode(&body); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		limpa := make([]string, 0, len(body.AllowList))
		for _, num := range body.AllowList {
			n := strings.TrimSpace(num)
			if n != "" {
				limpa = append(limpa, n)
			}
		}
		cfg := map[string]interface{}{
			"allow_list":     limpa,
			"self_chat_only": body.SelfChatOnly,
			"updated_at":     time.Now().UTC().Format(time.RFC3339),
		}
		raw, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			jsonResponse(w, map[string]string{"error": "erro ao serializar config"}, http.StatusInternalServerError)
			return
		}
		cfgPath := filepath.Clean(filepath.Join(jambuDir, "agentes", "whatsapp_config.json"))
		if err := os.MkdirAll(filepath.Dir(cfgPath), 0750); err != nil {
			jsonResponse(w, map[string]string{"error": "erro ao criar diretório"}, http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(cfgPath, raw, 0600); err != nil {
			jsonResponse(w, map[string]string{"error": "erro ao salvar config"}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "config": cfg}, http.StatusOK)
	}))

	// 💻 Módulo 2: Terminal Web Interativo (PTY + WebSocket) e Túnel Reverso PC Local
	termHandler := terminal.NewHandler(jambuDir, authMgr.Authorized)
	mux.HandleFunc("GET /ws/terminal", termHandler.HandleWebSocket)
	mux.HandleFunc("GET /ws/tunnel/agent", termHandler.HandleAgentTunnel)
	mux.HandleFunc("GET /api/terminal/status", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		osInfo := parser.GetSystemOSInfo()
		jsonResponse(w, map[string]interface{}{
			"cloud":          true,
			"local":          termHandler.IsAgentConnected(),
			"terminal_title": osInfo.TerminalTitle,
			"os_info":        osInfo,
		}, http.StatusOK)
	}))

	// 📸 Módulo Terminal: Upload de Imagem/Mídia via Câmera ou Galeria Mobile (para passar fotos ao Claude / Lucy / bash)
	mux.HandleFunc("POST /api/terminal/upload-media", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(50 << 20); err != nil {
			jsonResponse(w, map[string]string{"error": "Arquivo excede o limite permitido (50MB)"}, http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("media")
		if err != nil {
			jsonResponse(w, map[string]string{"error": "Nenhum arquivo enviado"}, http.StatusBadRequest)
			return
		}
		defer file.Close()

		homeDir, err := os.UserHomeDir()
		if err != nil || homeDir == "" {
			homeDir = jambuDir
		}
		uploadDir := filepath.Join(homeDir, "Downloads")
		_ = os.MkdirAll(uploadDir, 0755)

		ext := filepath.Ext(header.Filename)
		if ext == "" {
			ext = ".jpg"
		}
		cleanName := fmt.Sprintf("terminal_media_%s%s", time.Now().Format("20060102_150405"), ext)
		dstPath := filepath.Join(uploadDir, cleanName)

		dst, err := os.Create(dstPath)
		if err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao criar arquivo: %v", err)}, http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			jsonResponse(w, map[string]string{"error": fmt.Sprintf("Erro ao gravar mídia: %v", err)}, http.StatusInternalServerError)
			return
		}

		log.Printf("📸 [TERMINAL MEDIA] Imagem recebida com sucesso: %s", dstPath)
		jsonResponse(w, map[string]interface{}{
			"ok":   true,
			"path": dstPath,
			"name": cleanName,
		}, http.StatusOK)
	}))

	// 🎬 Módulo 3: Servidor de Conteúdos Estáticos (Vídeos, Carrosséis e Thumbnails)
	conteudoDir := filepath.Join(jambuDir, "conteudo")
	_ = os.MkdirAll(conteudoDir, 0755)
	mux.Handle("GET /conteudo/", requireAuthHandler(http.StripPrefix("/conteudo/", http.FileServer(http.Dir(conteudoDir)))))

	// 🎬 API: Listar Conteúdos Gerados
	mux.HandleFunc("GET /api/conteudo", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		conteudos := parser.ListConteudos(jambuDir)
		jsonResponse(w, conteudos, http.StatusOK)
	}))

	// 💡 API: Pautas de Conteúdo geradas automaticamente do Jambu Vault (Restrito)
	mux.HandleFunc("GET /api/conteudo/pautas", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		pautas := parser.SuggestPautasFromVault(jambuDir)
		jsonResponse(w, map[string]interface{}{
			"pautas": pautas,
			"total":  len(pautas),
		}, http.StatusOK)
	}))

	// 🗑️ API: Excluir Mídia de Conteúdo (Move para a Lixeira .trash com segurança - Restrito)
	mux.HandleFunc("POST /api/conteudo/delete", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Tipo string `json:"tipo"`
			Slug string `json:"slug"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido"}, http.StatusBadRequest)
			return
		}
		if payload.Tipo == "" || payload.Slug == "" {
			jsonResponse(w, map[string]string{"error": "Parâmetros 'tipo' e 'slug' são obrigatórios"}, http.StatusBadRequest)
			return
		}
		trashPath, err := parser.DeleteConteudoItem(jambuDir, payload.Tipo, payload.Slug)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		jsonResponse(w, map[string]interface{}{
			"ok":         true,
			"message":    "Mídia movida para a Lixeira com sucesso",
			"slug":       payload.Slug,
			"trash_path": trashPath,
		}, http.StatusOK)
	}))

	// 🌐 API: Salvar ou Editar Projeto Web / Site
	mux.HandleFunc("POST /api/conteudo/sites/save", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var payload parser.SitePayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			jsonResponse(w, map[string]string{"error": "JSON inválido: " + err.Error()}, http.StatusBadRequest)
			return
		}
		item, err := parser.SaveSiteItem(jambuDir, payload)
		if err != nil {
			jsonResponse(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
			return
		}
		jsonResponse(w, map[string]interface{}{
			"ok":      true,
			"message": "Projeto web salvo com sucesso!",
			"site":    item,
		}, http.StatusOK)
	}))

	// 🔄 Módulo 4: Sincronização Contínua Git & Webhooks (PC ↔ Celular / Nuvem)
	mux.HandleFunc("POST /api/webhook/github", syncer.HandleWebhookGitHub)
	mux.HandleFunc("POST /api/sync/pull", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		out, err := syncer.Pull()
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "output": out, "synced_at": time.Now().Format(time.RFC3339)}, http.StatusOK)
	}))
	mux.HandleFunc("POST /api/sync/push", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		out, err := syncer.Push("")
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]interface{}{"ok": true, "output": out, "synced_at": time.Now().Format(time.RFC3339)}, http.StatusOK)
	}))

	// 🔄 Módulo 4.1: Auto-Update Nativo via GitHub Releases (validação SHA-256)
	updaterSvc := updater.New("v" + strings.TrimPrefix(ConsoleVersion, "v"))
	mux.HandleFunc("GET /api/updater/status", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		st, err := updaterSvc.Check(r.Context())
		if err != nil {
			jsonResponse(w, map[string]interface{}{
				"ok":              false,
				"current_version": updaterSvc.CurrentVersion,
				"error":           err.Error(),
			}, http.StatusOK)
			return
		}
		jsonResponse(w, map[string]interface{}{
			"ok":               true,
			"current_version":  st.CurrentVersion,
			"latest_version":   st.LatestVersion,
			"update_available": st.UpdateAvailable,
			"release_url":      st.ReleaseURL,
			"asset_name":       st.AssetName,
			"checked_at":       st.CheckedAt,
		}, http.StatusOK)
	}))
	mux.HandleFunc("POST /api/updater/apply", requireAuth(func(w http.ResponseWriter, r *http.Request) {
		st, err := updaterSvc.Apply(r.Context(), "")
		if err != nil {
			jsonResponse(w, map[string]interface{}{"ok": false, "error": err.Error()}, http.StatusInternalServerError)
			return
		}
		if !st.UpdateAvailable {
			jsonResponse(w, map[string]interface{}{
				"ok":      true,
				"message": "O Jambu Core Console já está na versão mais recente (" + st.CurrentVersion + ").",
			}, http.StatusOK)
			return
		}
		jsonResponse(w, map[string]interface{}{
			"ok":         true,
			"updated_to": st.LatestVersion,
			"restarting": true,
			"message":    "Atualização " + st.LatestVersion + " aplicada com SHA-256 verificado! Reiniciando console...",
		}, http.StatusOK)
		go func() {
			time.Sleep(800 * time.Millisecond)
			log.Printf("🔄 [UPDATER] Reiniciando Jambu Core Console para ativar versão %s...", st.LatestVersion)
			os.Exit(0)
		}()
	}))

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Printf("🚀 [JAMBU CORE CONSOLE] Ouvindo em http://0.0.0.0:%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Erro no servidor HTTP: %v", err)
	}
}
