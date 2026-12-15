package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGoogleOAuthBloqueiaEmailNaoAutorizadoEAutorizaDono(t *testing.T) {
	fakeGoogle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"access_token": r.FormValue("code")})
		case "/userinfo":
			authHdr := r.Header.Get("Authorization")
			email := "invasor@gmail.com"
			if strings.Contains(authHdr, "codigo-dono") {
				email = "lucivaldo@gmail.com"
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"email":          email,
				"email_verified": true,
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer fakeGoogle.Close()

	mgr, _, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("erro ao criar auth manager: %v", err)
	}

	g := &GoogleOAuth{
		ClientID:      "cid-test",
		ClientSecret:  "csec-test",
		RedirectURI:   "https://jambu-core.lucivaldo.cloud/auth/google/callback",
		AllowedEmails: map[string]bool{"lucivaldo@gmail.com": true},
		HTTPClient:    fakeGoogle.Client(),
		TokenEndpoint: fakeGoogle.URL + "/token",
		UserInfoURL:   fakeGoogle.URL + "/userinfo",
	}

	cb := g.HandleCallback(mgr)

	// 1. Deve barrar CSRF (state divergente)
	reqCSRF := httptest.NewRequest(http.MethodGet, "/auth/google/callback?code=codigo-dono&state=errado", nil)
	reqCSRF.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "certo"})
	recCSRF := httptest.NewRecorder()
	cb(recCSRF, reqCSRF)
	if recCSRF.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400 para state CSRF inválido, obtido %d", recCSRF.Code)
	}

	// 2. Deve barrar conta Google de terceiros (403 Forbidden)
	reqIntruder := httptest.NewRequest(http.MethodGet, "/auth/google/callback?code=codigo-invasor&state=st1", nil)
	reqIntruder.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "st1"})
	recIntruder := httptest.NewRecorder()
	cb(recIntruder, reqIntruder)
	if recIntruder.Code != http.StatusForbidden {
		t.Fatalf("esperado 403 para e-mail não autorizado, obtido %d", recIntruder.Code)
	}

	// 3. Deve autorizar o dono e emitir cookie de sessão válido
	reqOwner := httptest.NewRequest(http.MethodGet, "/auth/google/callback?code=codigo-dono&state=st2", nil)
	reqOwner.AddCookie(&http.Cookie{Name: oauthStateCookie, Value: "st2"})
	recOwner := httptest.NewRecorder()
	cb(recOwner, reqOwner)
	if recOwner.Code != http.StatusTemporaryRedirect {
		t.Fatalf("esperado 307 para dono autorizado, obtido %d", recOwner.Code)
	}
	var sessionCookie *http.Cookie
	for _, c := range recOwner.Result().Cookies() {
		if c.Name == CookieName && c.Value != "" {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatalf("esperado cookie de sessão %s após login Google", CookieName)
	}
}
