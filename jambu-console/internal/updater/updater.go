package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Status resume o estado de atualização do binário atual frente ao GitHub Releases.
type Status struct {
	CurrentVersion  string `json:"current_version"`
	LatestVersion   string `json:"latest_version"`
	UpdateAvailable bool   `json:"update_available"`
	ReleaseURL      string `json:"release_url,omitempty"`
	AssetName       string `json:"asset_name,omitempty"`
	AssetURL        string `json:"asset_url,omitempty"`
	ChecksumsURL    string `json:"checksums_url,omitempty"`
	Platform        string `json:"platform"`
	CheckedAt       string `json:"checked_at"`
}

// Service gerencia verificação e auto-atualização segura (SHA-256) do Jambu Console.
type Service struct {
	Repo           string
	CurrentVersion string
	APIBaseURL     string
	HTTPClient     *http.Client
	Token          string
	GOOS           string
	GOARCH         string
}

// New cria o serviço de atualização apontando para o repositório oficial.
func New(currentVersion string) *Service {
	repo := strings.TrimSpace(os.Getenv("JAMBU_UPDATE_REPO"))
	if repo == "" {
		repo = "luci-jr/jambu-core"
	}
	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("GH_TOKEN"))
	}
	return &Service{
		Repo:           repo,
		CurrentVersion: currentVersion,
		APIBaseURL:     "https://api.github.com",
		HTTPClient:     &http.Client{Timeout: 25 * time.Second},
		Token:          token,
		GOOS:           runtime.GOOS,
		GOARCH:         runtime.GOARCH,
	}
}

// ExpectedAssetName retorna o nome exato do binário publicado na release para o SO/arquitetura atual.
func (s *Service) ExpectedAssetName() string {
	goos := s.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := s.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	name := fmt.Sprintf("jambu-console-%s-%s", goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

type ghRelease struct {
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		APIURL             string `json:"url"`
	} `json:"assets"`
}

// Check consulta a última release publicada no GitHub e verifica se há versão mais nova.
func (s *Service) Check(ctx context.Context) (*Status, error) {
	url := fmt.Sprintf("%s/repos/%s/releases/latest", strings.TrimRight(s.APIBaseURL, "/"), s.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "jambu-core-console/"+s.CurrentVersion)
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}

	client := s.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("falha ao consultar GitHub Releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return &Status{
			CurrentVersion:  s.CurrentVersion,
			LatestVersion:   s.CurrentVersion,
			UpdateAvailable: false,
			Platform:        s.ExpectedAssetName(),
			CheckedAt:       time.Now().Format(time.RFC3339),
		}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub Releases respondeu status %d", resp.StatusCode)
	}

	var rel ghRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&rel); err != nil {
		return nil, fmt.Errorf("resposta inválida do GitHub Releases: %w", err)
	}

	wantAsset := s.ExpectedAssetName()
	st := &Status{
		CurrentVersion:  s.CurrentVersion,
		LatestVersion:   rel.TagName,
		UpdateAvailable: IsNewerVersion(s.CurrentVersion, rel.TagName),
		ReleaseURL:      rel.HTMLURL,
		AssetName:       wantAsset,
		Platform:        wantAsset,
		CheckedAt:       time.Now().Format(time.RFC3339),
	}

	for _, a := range rel.Assets {
		dlURL := a.BrowserDownloadURL
		if s.Token != "" && a.APIURL != "" {
			dlURL = a.APIURL
		}
		if a.Name == wantAsset {
			st.AssetURL = dlURL
		}
		if a.Name == "checksums.txt" {
			st.ChecksumsURL = dlURL
		}
	}

	return st, nil
}

// Apply baixa o binário mais recente, valida o SHA-256 contra checksums.txt e substitui o executável alvo.
func (s *Service) Apply(ctx context.Context, targetExePath string) (*Status, error) {
	st, err := s.Check(ctx)
	if err != nil {
		return nil, err
	}
	if !st.UpdateAvailable {
		return st, nil
	}
	if st.AssetURL == "" || st.ChecksumsURL == "" {
		return nil, errors.New("release não contém binário compatível ou arquivo checksums.txt")
	}

	if targetExePath == "" {
		exe, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("não foi possível localizar executável atual: %w", err)
		}
		targetExePath, err = filepath.EvalSymlinks(exe)
		if err != nil {
			targetExePath = exe
		}
	}

	// 1. Baixar e parsear checksums.txt
	expectedHash, err := s.fetchExpectedSHA256(ctx, st.ChecksumsURL, st.AssetName)
	if err != nil {
		return nil, err
	}

	// 2. Baixar binário para arquivo temporário no mesmo diretório (garante rename atômico)
	dir := filepath.Dir(targetExePath)
	tmpFile, err := os.CreateTemp(dir, ".jambu-update-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("sem permissão de escrita em %s: %w", dir, err)
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		_ = tmpFile.Close()
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	actualHash, err := s.downloadAndHash(ctx, st.AssetURL, tmpFile)
	if err != nil {
		return nil, err
	}
	if err := tmpFile.Close(); err != nil {
		return nil, err
	}

	// 3. Verificação estrita SHA-256
	if !strings.EqualFold(actualHash, expectedHash) {
		return nil, fmt.Errorf("falha na verificação SHA-256 (esperado %s, obtido %s)", expectedHash, actualHash)
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return nil, err
	}

	// 4. Substituição segura (Windows não permite sobrescrever .exe em uso sem renomear o antigo antes)
	backupPath := targetExePath + ".old"
	_ = os.Remove(backupPath)
	if _, err := os.Stat(targetExePath); err == nil {
		if err := os.Rename(targetExePath, backupPath); err != nil {
			return nil, fmt.Errorf("falha ao mover executável atual: %w", err)
		}
	}
	if err := os.Rename(tmpPath, targetExePath); err != nil {
		// Rollback automático em caso de erro
		_ = os.Rename(backupPath, targetExePath)
		return nil, fmt.Errorf("falha ao aplicar novo executável: %w", err)
	}
	cleanupTmp = false
	if runtime.GOOS != "windows" {
		_ = os.Remove(backupPath)
	}

	return st, nil
}

func (s *Service) fetchExpectedSHA256(ctx context.Context, checksumsURL, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumsURL, nil)
	if err != nil {
		return "", err
	}
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
		req.Header.Set("Accept", "application/octet-stream")
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("falha ao baixar checksums.txt: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("erro ao baixar checksums.txt (status %d)", resp.StatusCode)
	}

	scanner := bufio.NewScanner(io.LimitReader(resp.Body, 512<<10))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 {
			name := strings.TrimPrefix(fields[1], "*")
			if name == assetName {
				return strings.ToLower(fields[0]), nil
			}
		}
	}
	return "", fmt.Errorf("checksum para %s não encontrado em checksums.txt", assetName)
}

func (s *Service) downloadAndHash(ctx context.Context, assetURL string, dst io.Writer) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return "", err
	}
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
		req.Header.Set("Accept", "application/octet-stream")
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("falha ao baixar nova versão: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("erro ao baixar binário (status %d)", resp.StatusCode)
	}

	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(dst, h), io.LimitReader(resp.Body, 150<<20)); err != nil {
		return "", fmt.Errorf("erro ao gravar download: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// IsNewerVersion compara duas tags semver (ex: "v3.0.0" vs "v3.1.0").
func IsNewerVersion(current, latest string) bool {
	cParts := parseSemver(current)
	lParts := parseSemver(latest)
	for i := 0; i < 3; i++ {
		if lParts[i] > cParts[i] {
			return true
		}
		if lParts[i] < cParts[i] {
			return false
		}
	}
	return false
}

func parseSemver(v string) [3]int {
	v = strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V"))
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil {
			out[i] = n
		}
	}
	return out
}
