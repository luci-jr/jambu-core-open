// Package main executa o Brief diário ou Digest semanal determinístico do Jambu Core (zero LLM).
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/luci-jr/jambu-mcp/internal/tools"
)

func main() {
	mode := flag.String("mode", "brief", "Modo de execução: 'brief' (diário) ou 'digest' (semanal)")
	dias := flag.Int("dias", 7, "Janela em dias para o modo 'digest'")
	notify := flag.Bool("notify", true, "Enviar notificação desktop via notify-send quando disponível")
	flag.Parse()

	paths, err := config.GetPaths()
	if err != nil {
		log.Fatalf("erro resolvendo caminhos do Jambu Core: %v", err)
	}

	agora := time.Now()
	var subpasta, nomeArq, conteudo, tituloNotif string

	switch strings.ToLower(strings.TrimSpace(*mode)) {
	case "brief":
		subpasta = "brief"
		nomeArq = agora.Format("2006-01-02") + "_brief.md"
		conteudo = tools.GerarBrief(paths, agora.UTC())
		tituloNotif = "Jambu Core — Brief Diário"
	case "digest":
		subpasta = "digest"
		nomeArq = agora.Format("2006-01-02") + "_digest-semanal.md"
		conteudo = tools.GerarDigest(paths, agora.UTC(), *dias)
		tituloNotif = "Jambu Core — Digest Semanal"
	default:
		log.Fatalf("modo inválido %q: use 'brief' ou 'digest'", *mode)
	}

	outDir := filepath.Join(paths.RelatoriosDir, subpasta)
	if err := os.MkdirAll(outDir, 0750); err != nil {
		log.Fatalf("erro criando diretório %s: %v", outDir, err)
	}
	outPath := filepath.Clean(filepath.Join(outDir, nomeArq))
	if err := os.WriteFile(outPath, []byte(conteudo), 0600); err != nil {
		log.Fatalf("erro gravando relatório %s: %v", outPath, err)
	}
	fmt.Printf("Relatório salvo em: %s\n", outPath)

	if *notify {
		if bin, err := exec.LookPath("notify-send"); err == nil {
			resumo := fmt.Sprintf("Salvo em relatorios/%s/%s", subpasta, nomeArq)
			// #nosec G204 -- binário resolvido por LookPath e argumentos fixos/formatados
			_ = exec.Command(bin, tituloNotif, resumo).Run()
		}
	}
}
