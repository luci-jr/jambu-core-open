package main

import (
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	"github.com/luci-jr/jambu-console/internal/localpty"
)

const (
	AgentVersion    = "1.0.0"
	DefaultEndpoint = "wss://jambu-console.lucivaldo.cloud/ws/tunnel/agent"
)

func resolveToken(tokenFlag string) string {
	if tokenFlag != "" {
		return tokenFlag
	}
	if t := os.Getenv("CONSOLE_AUTH_TOKEN"); t != "" {
		return t
	}
	if t := os.Getenv("JAMBU_CORE_AUTH_TOKEN"); t != "" {
		return t
	}

	// Tenta ler .console_pass do repositório local
	home, _ := os.UserHomeDir()
	candidatePaths := []string{
		filepath.Join(home, "Documents/GitHub/projetos/jambu-core/.console_pass"),
		filepath.Join(home, "Documentos/GitHub/projetos/jambu-core/.console_pass"),
		filepath.Join(home, ".console_pass"),
	}
	for _, p := range candidatePaths {
		if data, err := os.ReadFile(p); err == nil {
			if s := strings.TrimSpace(string(data)); s != "" {
				return s
			}
		}
	}
	// Sem senha padrão: o agente não se conecta sem credencial explícita.
	return ""
}

func main() {
	serverURL := flag.String("url", DefaultEndpoint, "URL WebSocket do túnel do Jambu Core Console")
	token := flag.String("token", "", "Token / Senha Mestra de autenticação")
	shellPath := flag.String("shell", "", "Shell a ser executado (padrão: $SHELL ou /bin/bash)")
	flag.Parse()

	masterToken := resolveToken(*token)
	if masterToken == "" {
		log.Fatal("Nenhuma credencial encontrada. Use -token, JAMBU_CORE_AUTH_TOKEN ou um arquivo .console_pass.")
	}

	releaseLock, err := acquireSingleInstanceLock("Local\\JambuCoreAgentSingleton")
	if err != nil {
		log.Printf("ℹ️ [JAMBU CORE AGENT] %v. Encerrando instância duplicada.", err)
		return
	}
	defer releaseLock()

	log.Printf("🌌 [JAMBU CORE AGENT v%s] Inicializando agente reverso de terminal local...", AgentVersion)
	log.Printf("🔗 [JAMBU CORE AGENT] Servidor alvo: %s", *serverURL)

	// Intercepta sinais do sistema para encerramento gracioso
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("\n🛑 [JAMBU CORE AGENT] Encerrando agente reverso...")
		os.Exit(0)
	}()

	selectedShell := *shellPath
	if selectedShell == "" && runtime.GOOS != "windows" {
		selectedShell = os.Getenv("SHELL")
		if selectedShell == "" {
			selectedShell = "/bin/bash"
		}
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = os.TempDir()
	}

	// Loop infinito de reconexão resiliente
	for {
		err := runSession(*serverURL, masterToken, selectedShell, homeDir)
		if err != nil {
			log.Printf("⚠️ [JAMBU CORE AGENT] Sessão desconectada: %v. Reconectando em 3s...", err)
		}
		time.Sleep(3 * time.Second)
	}
}

func runSession(rawURL, token, shell, homeDir string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("URL inválida: %w", err)
	}

	q := u.Query()
	q.Set("token", token)
	u.RawQuery = q.Encode()

	dialer := websocket.Dialer{
		TLSClientConfig:  &tls.Config{InsecureSkipVerify: false},
		HandshakeTimeout: 10 * time.Second,
	}

	header := http.Header{}
	header.Set("User-Agent", "JambuCoreLocalAgent/"+AgentVersion)

	log.Printf("🔌 [JAMBU CORE AGENT] Conectando ao túnel do Jambu Core Console...")
	conn, resp, err := dialer.Dial(u.String(), header)
	if err != nil {
		if resp != nil {
			return fmt.Errorf("falha ao discar (HTTP %d): %w", resp.StatusCode, err)
		}
		return fmt.Errorf("falha ao discar: %w", err)
	}
	defer conn.Close()

	log.Printf("✅ [JAMBU CORE AGENT] Conexão estabelecida com sucesso com a nuvem Jambu Core!")

	var wsWriteMu sync.Mutex

	var args []string
	if runtime.GOOS != "windows" && shell != "" {
		args = []string{"--login"}
	}
	env := append(os.Environ(),
		"TERM=xterm-256color",
		"COLORTERM=truecolor",
		"JAMBU_CORE_NODE=local",
	)

	ptySess, err := localpty.Start(shell, args, homeDir, env, 120, 30)
	if err != nil {
		return fmt.Errorf("falha ao iniciar PTY local: %w", err)
	}
	defer func() {
		_ = ptySess.Close()
	}()

	var once sync.Once
	closeAll := func() {
		once.Do(func() {
			_ = ptySess.Close()
			_ = conn.Close()
		})
	}

	// Configura timeouts de leitura e Pong handler
	_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Goroutine: Ticker Keep-Alive ping a cada 15 segundos protegido por mutex
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	go func() {
		for range ticker.C {
			wsWriteMu.Lock()
			err := conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"ping"}`))
			wsWriteMu.Unlock()
			if err != nil {
				closeAll()
				return
			}
		}
	}()

	// Goroutine: Lê saída do PTY local e envia como BinaryMessage para a nuvem
	go func() {
		defer closeAll()
		buf := make([]byte, 4096)
		for {
			n, err := ptySess.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("ℹ️ [JAMBU CORE AGENT] PTY stdout encerrado: %v", err)
				}
				return
			}
			wsWriteMu.Lock()
			err = conn.WriteMessage(websocket.BinaryMessage, buf[:n])
			wsWriteMu.Unlock()
			if err != nil {
				return
			}
		}
	}()

	// Loop principal: Lê do WebSocket e repassa para o PTY local
	for {
		msgType, p, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		if msgType == websocket.TextMessage {
			var ctrl struct {
				Type string `json:"type"`
				Cols uint16 `json:"cols"`
				Rows uint16 `json:"rows"`
			}
			if err := json.Unmarshal(p, &ctrl); err == nil {
				if ctrl.Type == "pong" {
					continue
				}
				if ctrl.Type == "resize" && ctrl.Cols > 0 && ctrl.Rows > 0 {
					_ = ptySess.Resize(ctrl.Cols, ctrl.Rows)
					continue
				}
			}
		}

		if msgType == websocket.BinaryMessage || msgType == websocket.TextMessage {
			if _, err := ptySess.Write(p); err != nil {
				return err
			}
		}
	}
}
