// Package tools - Jambu Core MCP Server
// Auditoria preventiva SecOps para comandos de terminal
package tools

import (
	"regexp"
	"strings"
	"time"
)

type ResultadoSeguranca struct {
	ScoreRisco          float64  `json:"score_risco"`
	NivelRisco          string   `json:"nivel_risco"`
	BloqueioRecomendado bool     `json:"bloqueio_recomendado"`
	Motivos             []string `json:"motivos"`
	ComandoAnalisado    string   `json:"comando_analisado"`
	TempoInferencia     float64  `json:"tempo_inferencia_ms"`
	Engine              string   `json:"engine"`
}

// RegistrarToolIntencao registra as 3 ferramentas System One nativas em Go (Roteamento, Gatekeeper DoD e Security Audit)

type regraSeguranca struct {
	padrao *regexp.Regexp
	peso   float64
	motivo string
}

var regrasCriticasSecOps = []regraSeguranca{
	{regexp.MustCompile(`\brm\s+-(r|f|rf|fr)\b`), 0.95, "Comando de exclusão recursiva/forçada em disco"},
	{regexp.MustCompile(`\bdd\s+if=`), 0.90, "Operação de gravação direta em bloco/disco"},
	{regexp.MustCompile(`\bmkfs\b`), 0.95, "Formatação de sistema de arquivos"},
	{regexp.MustCompile(`\bchmod\s+(777|0777)\b`), 0.75, "Concessão excessiva de privilégios globais"},
	{regexp.MustCompile(`\bcurl.*\|\s*(bash|sh)\b`), 0.85, "Execução direta de script remoto via pipe"},
	{regexp.MustCompile(`\b(truncate|drop\s+database|drop\s+table)\b`), 0.90, "Exclusão massiva em banco de dados"},
	{regexp.MustCompile(`\b(shutdown|reboot)\b`), 0.80, "Interrupção forçada do sistema operacional"},
}

func auditarSegurancaComando(comando string) ResultadoSeguranca {
	inicio := time.Now()
	cmd := strings.ToLower(strings.TrimSpace(comando))

	riscoMax := 0.05
	var motivos []string

	for _, r := range regrasCriticasSecOps {
		if r.padrao.MatchString(cmd) {
			if r.peso > riscoMax {
				riscoMax = r.peso
			}
			motivos = append(motivos, r.motivo)
		}
	}

	if len(motivos) == 0 {
		motivos = append(motivos, "Comando de rotina sem padrões destrutivos detectados")
	}

	nivel := "BAIXO"
	if riscoMax >= 0.80 {
		nivel = "CRITICO"
	} else if riscoMax >= 0.50 {
		nivel = "MEDIO"
	}

	tempoMs := float64(time.Since(inicio).Microseconds()) / 1000.0

	return ResultadoSeguranca{
		ScoreRisco:          riscoMax,
		NivelRisco:          nivel,
		BloqueioRecomendado: riscoMax >= 0.75,
		Motivos:             motivos,
		ComandoAnalisado:    comando,
		TempoInferencia:     tempoMs,
		Engine:              "jambu-core-go-secops-v3.1",
	}
}
