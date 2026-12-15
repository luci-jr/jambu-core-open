// Package tools - Jambu Core MCP Server
// Registro das ferramentas de roteamento, Gatekeeper DoD e auditoria SecOps
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const defaultTemperature = 0.85

func RegistrarToolIntencao(s *server.MCPServer, paths *config.Paths) {
	// 1. Tool: jambu_core_rotear_intencao
	toolIntencao := mcp.NewTool("jambu_core_rotear_intencao",
		mcp.WithDescription("Classificador ultrarrápido 'System One' nativo em Go com calibração Softmax Temperature Scaling (<0.1ms). Tria a intenção do usuário e retorna o especialista ideal do squad."),
		mcp.WithString("prompt", mcp.Required(), mcp.Description("Mensagem, pergunta ou comando do desenvolvedor para triagem")),
	)

	s.AddTool(toolIntencao, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		prompt, err := request.RequireString("prompt")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'prompt' é obrigatório."), nil
		}

		resultado := classificarPromptSoftmax(prompt, paths)
		dadosJson, err := json.MarshalIndent(resultado, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao serializar resultado: %v", err)), nil
		}

		respostaFormatada := fmt.Sprintf(
			"# ⚡ Triagem Rápida System One (Jambu Core Go Engine — %s)\n\n"+
				"- **Especialista Sugerido:** `%s`\n"+
				"- **Confiança Calibrada (Softmax):** %.1f%%\n"+
				"- **Categoria:** `%s`\n"+
				"- **Nível de Urgência:** `%s`\n"+
				"- **Comando Imediato:** `%s`\n"+
				"- **Latência de Inferência:** `%.3f ms`\n\n"+
				"### Justificativa da Decisão:\n%s\n\n"+
				"```json\n%s\n```",
			resultado.Engine,
			resultado.Agente,
			resultado.Confianca*100,
			resultado.Categoria,
			resultado.Urgencia,
			resultado.ComandoSugerido,
			resultado.TempoInferencia,
			resultado.Justificativa,
			string(dadosJson),
		)

		return mcp.NewToolResultText(respostaFormatada), nil
	})

	// 2. Tool: jambu_core_validar_dod (Antigo Laya /gatekeeper)
	toolGatekeeper := mcp.NewTool("jambu_core_validar_dod",
		mcp.WithDescription("P.O. Gatekeeper & Definition of Done (DoD) nativo em Go. Audita se os entregáveis atendem 100% dos requisitos do objetivo com calibração Sigmoid, prevenindo scope drift."),
		mcp.WithString("objetivo", mcp.Required(), mcp.Description("Requisitos originais separados por ponto-e-vírgula ou quebra de linha")),
		mcp.WithString("entregaveis", mcp.Required(), mcp.Description("Descrição detalhada do que foi efetivamente construído, testado e entregue")),
	)

	s.AddTool(toolGatekeeper, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		objetivo, err := request.RequireString("objetivo")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'objetivo' é obrigatório."), nil
		}
		entregaveis, err := request.RequireString("entregaveis")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'entregaveis' é obrigatório."), nil
		}

		res := validarDoD(objetivo, entregaveis)
		dadosJson, _ := json.MarshalIndent(res, "", "  ")
		statusStr := "✅ APROVADO (Sem Scope Drift)"
		if !res.Aprovado {
			statusStr = "❌ REPROVADO (Pendências ou Scope Drift Detectado)"
		}

		texto := fmt.Sprintf(
			"# 🛡️ Auditoria P.O. Gatekeeper (Definition of Done)\n\n"+
				"- **Veredito:** %s\n"+
				"- **Probabilidade de Conformidade:** %.1f%%\n"+
				"- **Requisitos Atendidos:** %d de %d\n\n"+
				"```json\n%s\n```",
			statusStr, res.ProbabilidadeConformidade*100, len(res.RequisitosAtendidos), res.RequisitosTotais, string(dadosJson),
		)
		return mcp.NewToolResultText(texto), nil
	})

	// 3. Tool: jambu_core_auditar_comando (Antigo Laya /security)
	toolSecurity := mcp.NewTool("jambu_core_auditar_comando",
		mcp.WithDescription("Auditoria de segurança SecOps em tempo real para comandos de terminal e operações de disco/banco. Calcula o score de risco (0.0 a 1.0) e recomenda bloqueio preventivo."),
		mcp.WithString("comando", mcp.Required(), mcp.Description("Comando bash/shell ou query SQL a ser avaliado antes da execução")),
	)

	s.AddTool(toolSecurity, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		comando, err := request.RequireString("comando")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'comando' é obrigatório."), nil
		}

		res := auditarSegurancaComando(comando)
		dadosJson, _ := json.MarshalIndent(res, "", "  ")
		texto := fmt.Sprintf(
			"# 🔒 Auditoria Preventiva SecOps — Comando de Terminal\n\n"+
				"- **Nível de Risco:** `%s` (Score: %.2f)\n"+
				"- **Bloqueio Recomendado:** `%v`\n"+
				"- **Motivos:** %s\n\n"+
				"```json\n%s\n```",
			res.NivelRisco, res.ScoreRisco, res.BloqueioRecomendado, strings.Join(res.Motivos, "; "), string(dadosJson),
		)
		return mcp.NewToolResultText(texto), nil
	})
}
