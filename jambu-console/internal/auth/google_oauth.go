package auth

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const oauthStateCookie = "jambu_oauth_state"

// GoogleOAuth gerencia o fluxo OAuth 2.0 nativo com o Google (sem proxy ForwardAuth).
type GoogleOAuth struct {
	ClientID      string
	ClientSecret  string
	RedirectURI   string
	AllowedEmails map[string]bool
	HTTPClient    *http.Client
	TokenEndpoint string
	UserInfoURL   string
}

// NewGoogleOAuthFromEnv carrega a configuração do Google OAuth 2.0 das variáveis de ambiente.
// Só fica habilitado quando ClientID, ClientSecret e pelo menos 1 e-mail autorizado estiverem definidos.
func NewGoogleOAuthFromEnv() *GoogleOAuth {
	cid := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	csec := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	redir := strings.TrimSpace(os.Getenv("GOOGLE_REDIRECT_URI"))

	allowed := make(map[string]bool)
	for _, envKey := range []string{"GOOGLE_ALLOWED_EMAIL", "GOOGLE_ALLOWED_EMAILS"} {
		raw := strings.TrimSpace(os.Getenv(envKey))
		if raw == "" {
			continue
		}
		for _, part := range strings.Split(raw, ",") {
			email := strings.ToLower(strings.TrimSpace(part))
			if email != "" {
				allowed[email] = true
			}
		}
	}

	return &GoogleOAuth{
		ClientID:      cid,
		ClientSecret:  csec,
		RedirectURI:   redir,
		AllowedEmails: allowed,
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
		TokenEndpoint: "https://oauth2.googleapis.com/token",
		UserInfoURL:   "https://openidconnect.googleapis.com/v1/userinfo",
	}
}

// Enabled informa se o OAuth 2.0 nativo do Google está pronto para uso seguro.
func (g *GoogleOAuth) Enabled() bool {
	return g != nil && g.ClientID != "" && g.ClientSecret != "" && len(g.AllowedEmails) > 0
}

// ResolveRedirectURI determina a URL de callback com base em GOOGLE_REDIRECT_URI ou na requisição atual.
func (g *GoogleOAuth) ResolveRedirectURI(r *http.Request) string {
	if g.RedirectURI != "" {
		return g.RedirectURI
	}
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := r.Host
	if fh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); fh != "" {
		host = fh
	}
	return fmt.Sprintf("%s://%s/auth/google/callback", scheme, host)
}

// HandleStart inicia o redirecionamento OAuth 2.0 com proteção CSRF (cookie state).
func (g *GoogleOAuth) HandleStart(w http.ResponseWriter, r *http.Request) {
	if !g.Enabled() {
		http.NotFound(w, r)
		return
	}
	state, err := randomHex(24)
	if err != nil {
		http.Error(w, "Falha ao iniciar autenticação Google", http.StatusInternalServerError)
		return
	}

	isHTTPS := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     "/auth/google",
		HttpOnly: true,
		Secure:   isHTTPS,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	})

	q := url.Values{}
	q.Set("client_id", g.ClientID)
	q.Set("redirect_uri", g.ResolveRedirectURI(r))
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)
	q.Set("prompt", "select_account")

	http.Redirect(w, r, "https://accounts.google.com/o/oauth2/v2/auth?"+q.Encode(), http.StatusTemporaryRedirect)
}

// HandleCallback valida o state CSRF, troca o code pelo token, confirma o e-mail autorizado e cria sessão.
func (g *GoogleOAuth) HandleCallback(mgr *Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !g.Enabled() {
			http.NotFound(w, r)
			return
		}

		// 1. Valida state CSRF em tempo constante e limpa o cookie imediatamente
		stateCookie, err := r.Cookie(oauthStateCookie)
		http.SetCookie(w, &http.Cookie{
			Name:     oauthStateCookie,
			Value:    "",
			Path:     "/auth/google",
			HttpOnly: true,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
		})
		queryState := r.URL.Query().Get("state")
		if err != nil || stateCookie == nil || stateCookie.Value == "" || queryState == "" ||
			subtle.ConstantTimeCompare([]byte(stateCookie.Value), []byte(queryState)) != 1 {
			http.Error(w, "Sessão OAuth inválida ou expirada. Tente entrar novamente.", http.StatusBadRequest)
			return
		}

		if errParam := r.URL.Query().Get("error"); errParam != "" {
			http.Redirect(w, r, "/?auth=google_denied", http.StatusTemporaryRedirect)
			return
		}

		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			http.Error(w, "Código de autorização ausente.", http.StatusBadRequest)
			return
		}

		// 2. Troca code por access_token
		form := url.Values{}
		form.Set("code", code)
		form.Set("client_id", g.ClientID)
		form.Set("client_secret", g.ClientSecret)
		form.Set("redirect_uri", g.ResolveRedirectURI(r))
		form.Set("grant_type", "authorization_code")

		client := g.HTTPClient
		if client == nil {
			client = &http.Client{Timeout: 10 * time.Second}
		}

		tokenResp, err := client.PostForm(g.TokenEndpoint, form)
		if err != nil {
			http.Error(w, "Falha ao comunicar com o Google OAuth.", http.StatusBadGateway)
			return
		}
		defer tokenResp.Body.Close()

		if tokenResp.StatusCode != http.StatusOK {
			http.Error(w, "Google recusou a troca do código OAuth.", http.StatusUnauthorized)
			return
		}

		var tokPayload struct {
			AccessToken string `json:"access_token"`
		}
		if err := json.NewDecoder(io.LimitReader(tokenResp.Body, 1<<20)).Decode(&tokPayload); err != nil || tokPayload.AccessToken == "" {
			http.Error(w, "Resposta de token inválida do Google.", http.StatusBadGateway)
			return
		}

		// 3. Consulta userinfo para obter e-mail verificado
		reqInfo, err := http.NewRequestWithContext(r.Context(), http.MethodGet, g.UserInfoURL, nil)
		if err != nil {
			http.Error(w, "Erro interno ao consultar perfil Google.", http.StatusInternalServerError)
			return
		}
		reqInfo.Header.Set("Authorization", "Bearer "+tokPayload.AccessToken)

		infoResp, err := client.Do(reqInfo)
		if err != nil {
			http.Error(w, "Falha ao obter perfil da conta Google.", http.StatusBadGateway)
			return
		}
		defer infoResp.Body.Close()

		if infoResp.StatusCode != http.StatusOK {
			http.Error(w, "Não foi possível validar o perfil Google.", http.StatusUnauthorized)
			return
		}

		var userInfo struct {
			Email         string `json:"email"`
			EmailVerified bool   `json:"email_verified"`
		}
		if err := json.NewDecoder(io.LimitReader(infoResp.Body, 1<<20)).Decode(&userInfo); err != nil {
			http.Error(w, "Perfil Google inválido.", http.StatusBadGateway)
			return
		}

		email := strings.ToLower(strings.TrimSpace(userInfo.Email))
		if !userInfo.EmailVerified || !g.AllowedEmails[email] {
			http.Error(w, "Conta Google não autorizada para acessar este Jambu Core Console.", http.StatusForbidden)
			return
		}

		// 4. Emite sessão oficial do Jambu Core
		sessao, err := mgr.NewSession()
		if err != nil {
			http.Error(w, "Falha ao criar sessão.", http.StatusInternalServerError)
			return
		}
		SetCookie(w, r, sessao)
		http.Redirect(w, r, "/?auth=google_success", http.StatusTemporaryRedirect)
	}
}
