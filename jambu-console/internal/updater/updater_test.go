package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestIsNewerVersion(t *testing.T) {
	if !IsNewerVersion("v3.0.0", "v3.1.0") {
		t.Fatal("esperado v3.1.0 > v3.0.0")
	}
	if IsNewerVersion("v3.1.0", "v3.1.0") {
		t.Fatal("versões iguais não devem acusar update")
	}
	if IsNewerVersion("v3.2.0", "v3.1.9") {
		t.Fatal("versão menor não deve acusar update")
	}
}

func TestApplyValidaSHA256ESubstituiBinario(t *testing.T) {
	newBinContent := []byte("JAMBU-CONSOLE-V3.1.0-NOVO-BINARIO")
	sum := sha256.Sum256(newBinContent)
	validHash := hex.EncodeToString(sum[:])

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/luci-jr/jambu-core/releases/latest":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"tag_name": "v3.1.0",
				"html_url": "https://github.com/luci-jr/jambu-core/releases/tag/v3.1.0",
				"assets": []map[string]string{
					{"name": "jambu-console-linux-amd64", "browser_download_url": srvURL + "/dl/bin"},
					{"name": "checksums.txt", "browser_download_url": srvURL + "/dl/checksums.txt"},
				},
			})
		case "/dl/bin":
			_, _ = w.Write(newBinContent)
		case "/dl/checksums.txt":
			_, _ = fmt.Fprintf(w, "%s  jambu-console-linux-amd64\n", validHash)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	tmpDir := t.TempDir()
	targetExe := filepath.Join(tmpDir, "jambu-console")
	if err := os.WriteFile(targetExe, []byte("VERSAO-ANTIGA"), 0o755); err != nil {
		t.Fatalf("erro criando executável antigo: %v", err)
	}

	svc := &Service{
		Repo:           "luci-jr/jambu-core",
		CurrentVersion: "v3.0.0",
		APIBaseURL:     srv.URL,
		HTTPClient:     srv.Client(),
		GOOS:           "linux",
		GOARCH:         "amd64",
	}

	st, err := svc.Apply(context.Background(), targetExe)
	if err != nil {
		t.Fatalf("erro ao aplicar atualização válida: %v", err)
	}
	if !st.UpdateAvailable || st.LatestVersion != "v3.1.0" {
		t.Fatalf("status inesperado: %+v", st)
	}

	got, err := os.ReadFile(targetExe)
	if err != nil {
		t.Fatalf("erro lendo executável atualizado: %v", err)
	}
	if string(got) != string(newBinContent) {
		t.Fatalf("conteúdo do binário não atualizado: obtido %q", string(got))
	}
}
