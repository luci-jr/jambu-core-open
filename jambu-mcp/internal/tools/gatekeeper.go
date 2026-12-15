// Package tools - Jambu Core MCP Server
// Gatekeeper determinístico para validação de Definition of Done (DoD)
package tools

import (
	"math"
	"regexp"
	"strings"
	"time"
)

type ResultadoGatekeeper struct {
	Aprovado                  bool     `json:"aprovado"`
	ProbabilidadeConformidade float64  `json:"probabilidade_conformidade"`
	RequisitosTotais          int      `json:"requisitos_totais"`
	RequisitosAtendidos       []string `json:"requisitos_atendidos"`
	RequisitosPendentes       []string `json:"requisitos_pendentes"`
	ScopeDriftDetectado       bool     `json:"scope_drift_detectado"`
	TempoInferencia           float64  `json:"tempo_inferencia_ms"`
	Engine                    string   `json:"engine"`
}

// ResultadoSeguranca representa a auditoria preventiva de comandos de terminal

var splitRequisitosRegex = regexp.MustCompile(`[;\n,\.]+`)

func validarDoD(objetivo, entregaveis string) ResultadoGatekeeper {
	inicio := time.Now()
	objLower := strings.ToLower(objetivo)
	entLower := strings.ToLower(entregaveis)

	partes := splitRequisitosRegex.Split(objLower, -1)
	var requisitos []string
	for _, p := range partes {
		limpo := strings.TrimSpace(p)
		if len(limpo) > 3 {
			requisitos = append(requisitos, limpo)
		}
	}
	if len(requisitos) == 0 {
		requisitos = []string{strings.TrimSpace(objLower)}
	}

	var cobertos, pendentes []string
	for _, req := range requisitos {
		palavras := strings.Fields(req)
		var palavrasValidas []string
		for _, w := range palavras {
			if len(w) > 3 {
				palavrasValidas = append(palavrasValidas, w)
			}
		}
		if len(palavrasValidas) == 0 {
			continue
		}
		matches := 0
		for _, w := range palavrasValidas {
			if strings.Contains(entLower, w) {
				matches++
			}
		}
		cobertura := float64(matches) / float64(len(palavrasValidas))
		if cobertura >= 0.5 {
			cobertos = append(cobertos, req)
		} else {
			pendentes = append(pendentes, req)
		}
	}

	totalReqs := len(requisitos)
	taxaCobertura := 1.0
	if totalReqs > 0 {
		taxaCobertura = float64(len(cobertos)) / float64(totalReqs)
	}

	logit := (taxaCobertura - 0.7) * 8.0
	probConformidade := 1.0 / (1.0 + math.Exp(-logit/defaultTemperature))
	aprovado := probConformidade >= 0.75 && len(pendentes) == 0
	tempoMs := float64(time.Since(inicio).Microseconds()) / 1000.0

	return ResultadoGatekeeper{
		Aprovado:                  aprovado,
		ProbabilidadeConformidade: math.Round(probConformidade*10000) / 10000,
		RequisitosTotais:          totalReqs,
		RequisitosAtendidos:       cobertos,
		RequisitosPendentes:       pendentes,
		ScopeDriftDetectado:       len(pendentes) > 0,
		TempoInferencia:           tempoMs,
		Engine:                    "jambu-core-go-dod-v3.1",
	}
}
