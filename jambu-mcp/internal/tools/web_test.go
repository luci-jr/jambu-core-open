package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestExtrairLinkedInJobID(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "URL padrão do LinkedIn com query params",
			raw:  "https://www.linkedin.com/jobs/view/4500738840/?alternateChannel=search&eBP=NOT_ELIGIBLE_FOR_CHARGING",
			want: "4500738840",
		},
		{
			name: "URL com slug antes do ID",
			raw:  "https://www.linkedin.com/jobs/view/desenvolvedor-go-senior-at-empresa-4123456789/",
			want: "4123456789",
		},
		{
			name: "URL collections com currentJobId",
			raw:  "https://www.linkedin.com/jobs/collections/recommended/?currentJobId=4999888777",
			want: "4999888777",
		},
		{
			name: "URL não LinkedIn",
			raw:  "https://empresa.gupy.io/jobs/123456",
			want: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.raw)
			if err != nil {
				t.Fatalf("url inválida: %v", err)
			}
			got := extrairLinkedInJobID(u)
			if got != tc.want {
				t.Errorf("extrairLinkedInJobID(%q) = %q, esperado %q", tc.raw, got, tc.want)
			}
		})
	}
}

func TestValidarURLSeguraSSRF(t *testing.T) {
	blocked := []string{
		"http://localhost:8080",
		"http://127.0.0.1:8085/sse",
		"http://192.168.1.10/admin",
		"http://10.0.0.5:5432",
		"http://jambu-core-mcp.internal/sse",
		"file:///etc/passwd",
	}

	for _, u := range blocked {
		if _, err := validarURLSegura(u, true); err == nil {
			t.Errorf("esperava bloqueio SSRF para %q, mas foi aceita", u)
		}
	}

	if _, err := validarURLSegura("https://www.linkedin.com/jobs/view/4500738840/", true); err != nil {
		t.Errorf("URL pública válida foi rejeitada: %v", err)
	}
}

func TestLerVagaLinkedInViaGuestAPI(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/4500738840" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`
			<h2 class="top-card-layout__title">Engenheiro Backend Go Sênior</h2>
			<a class="topcard__org-name-link">Samaúma Tech</a>
			<span class="topcard__flavor--bullet">Remoto · Brasil</span>
			<div class="show-more-less-html__markup">
				<p>Buscamos pessoa desenvolvedora Go 1.22+.</p>
				<ul><li>Docker Swarm</li><li>PostgreSQL</li></ul>
			</div>
		`))
	}))
	defer srv.Close()

	f := &webFetcher{
		client:          srv.Client(),
		linkedInAPIBase: srv.URL,
		skipSSRFCheck:   true,
	}

	got, err := f.lerURL(context.Background(), "https://www.linkedin.com/jobs/view/4500738840/?alternateChannel=search")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}

	for _, want := range []string{"Engenheiro Backend Go Sênior", "Samaúma Tech", "Remoto · Brasil", "Go 1.22+", "• Docker Swarm"} {
		if !strings.Contains(got, want) {
			t.Errorf("esperava %q na saída:\n%s", want, got)
		}
	}
}

func TestLerURLViaJinaEFallbackHTML(t *testing.T) {
	jinaOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("# Artigo de Teste\nConteúdo em markdown limpo."))
	}))
	defer jinaOK.Close()

	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<html><head><script>alert(1)</script></head><body><h1>Título Fallback</h1><p>Texto direto da página.</p></body></html>`))
	}))
	defer target.Close()

	// 1. Caminho via Jina
	f1 := &webFetcher{
		client:         jinaOK.Client(),
		jinaReaderBase: jinaOK.URL,
		skipSSRFCheck:  true,
	}
	got1, err := f1.lerURL(context.Background(), target.URL)
	if err != nil {
		t.Fatalf("erro inesperado no caminho Jina: %v", err)
	}
	if !strings.Contains(got1, "Conteúdo em markdown limpo.") {
		t.Errorf("esperava conteúdo do Jina, obteve:\n%s", got1)
	}

	// 2. Fallback HTML quando Jina falha
	jinaFail := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "unavailable", http.StatusBadGateway)
	}))
	defer jinaFail.Close()

	f2 := &webFetcher{
		client:         target.Client(),
		jinaReaderBase: jinaFail.URL,
		skipSSRFCheck:  true,
	}
	got2, err := f2.lerURL(context.Background(), target.URL)
	if err != nil {
		t.Fatalf("erro inesperado no fallback HTML: %v", err)
	}
	if !strings.Contains(got2, "Título Fallback") || strings.Contains(got2, "alert(1)") {
		t.Errorf("fallback HTML falhou ou vazou script:\n%s", got2)
	}
}
