package terminal

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewHandlerAndAuthGuards(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ws/terminal", nil)

	// Handler sem função authorize deve negar acesso
	hNil := NewHandler("/tmp", nil)
	if hNil.checkAuth(req) {
		t.Fatal("esperava checkAuth=false quando authorize é nil")
	}
	if hNil.IsAgentConnected() {
		t.Fatal("esperava IsAgentConnected=false inicialmente")
	}

	rec := httptest.NewRecorder()
	hNil.HandleWebSocket(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("HandleWebSocket sem auth: esperava 401, obteve %d", rec.Code)
	}

	recTunnel := httptest.NewRecorder()
	hNil.HandleAgentTunnel(recTunnel, req)
	if recTunnel.Code != http.StatusUnauthorized {
		t.Errorf("HandleAgentTunnel sem auth: esperava 401, obteve %d", recTunnel.Code)
	}

	// Handler com authorize retornando true deve autorizar checkAuth
	hOk := NewHandler("/tmp", func(*http.Request) bool { return true })
	if !hOk.checkAuth(req) {
		t.Fatal("esperava checkAuth=true quando authorize retorna true")
	}
}
