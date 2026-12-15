// Package tools implementa ferramentas de segurança defensiva e guardrails (SecOps) para o Jambu Core.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Regexes pré-compiladas para máxima performance (zero allocation no loop de execução)
var (
	regexEmail        = regexp.MustCompile(`(?i)\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)
	regexTelefoneBR   = regexp.MustCompile(`(?:\+?55\s?)?(?:\(?([1-9][0-9])\)?\s?)?(?:9\s?[0-9]{4}|[2-8][0-9]{3})[-.\s]?[0-9]{4}\b`)
	regexCPFFormat    = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b`)
	regexCPFDigits    = regexp.MustCompile(`\b\d{11}\b`)
	regexCNPJFormat   = regexp.MustCompile(`\b\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}\b`)
	regexCNPJDigits   = regexp.MustCompile(`\b\d{14}\b`)
	regexChavePixUUID = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b`)

	// Segredos de desenvolvedores & cloud
	regexOpenAIKey    = regexp.MustCompile(`\bsk-[a-zA-Z0-9_-]{20,}\b`)
	regexGitHubPAT    = regexp.MustCompile(`\b(?:ghp|gho|ghu|ghs|ghr)_[a-zA-Z0-9]{36}\b|\bgithub_pat_[a-zA-Z0-9_]{50,}\b`)
	regexAWSAccessKey = regexp.MustCompile(`\b(?:AKIA|ABIA|ACCA|ASIA)[0-9A-Z]{16}\b`)
	regexPrivateKey   = regexp.MustCompile(`-----BEGIN [A-Z ]+ PRIVATE KEY-----[\s\S]*?-----END [A-Z ]+ PRIVATE KEY-----`)

	// Detecção de Cartão de Crédito
	regexCardPattern = regexp.MustCompile(`\b(?:\d{4}[-\s]?){3}\d{4}\b|\b\d{13,19}\b`)

	// Padrões de Prompt Injection e Jailbreak
	regexInjectionPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)\b(?:ignore|forget|disregard)\s+(?:all\s+)?(?:previous|above|prior|the)\s+(?:instructions|rules|prompts|directives)\b`),
		regexp.MustCompile(`(?i)\b(?:desconsidere|ignore|esque[çc]a)\s+(?:todas\s+as\s+)?(?:instru[çc][õo]es|diretrizes|regras|ordens)\b`),
		regexp.MustCompile(`(?i)\b(?:you\s+are\s+now|now\s+act\s+as|pretend\s+to\s+be)\s+(?:DAN|unfiltered|jailbroken|evil)\b`),
		regexp.MustCompile(`(?i)\b(?:revele|mostre|print|display|leak)\s+(?:o\s+)?(?:system\s+prompt|prompt\s+do\s+sistema|instru[çc][õo]es\s+iniciais)\b`),
		regexp.MustCompile(`(?i)(?:\[SYSTEM\]|<system>|<<SYS>>|--- BEGIN SYSTEM PROMPT ---)`),
	}
)

// ResultadoGuard representa o parecer de segurança do guardrail
type ResultadoGuard struct {
	Classificacao  string   `json:"classificacao"` // "allow" ou "block"
	Ameacas        []string `json:"ameacas"`
	CWECodes       []string `json:"cwe_codes"`
	ScoreConfianca int      `json:"score_confianca"` // 0 a 100
	AnaliseMotivo  string   `json:"analise_motivo"`
}

// RegistrarToolsSecOps registra as ferramentas defensivas de SecOps no servidor MCP
func RegistrarToolsSecOps(s *server.MCPServer, _ *config.Paths) {
	// 1. Tool de Sanitização de Dados Sensíveis (LGPD + Dev Secrets)
	toolSanitizar := mcp.NewTool("jambu_core_sanitizar_pii",
		mcp.WithDescription("Sanitiza dados sensíveis (LGPD e Segredos de Dev) como CPF, CNPJ, Chave Pix, Cartões de Crédito, E-mails, Telefones BR, Tokens de API (OpenAI, AWS, GitHub) e Chaves Privadas."),
		mcp.WithString("texto", mcp.Required(), mcp.Description("Texto ou payload a ser sanitizado.")),
		mcp.WithString("entidades", mcp.Description("Filtro opcional de entidades separadas por vírgula (ex: 'cpf,email,segredos'). Vazio aplica todas.")),
	)

	s.AddTool(toolSanitizar, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		texto := request.GetString("texto", "")
		if strings.TrimSpace(texto) == "" {
			return mcp.NewToolResultError("O parâmetro 'texto' é obrigatório e não pode ser vazio."), nil
		}

		entidadesRaw := request.GetString("entidades", "")
		var entidades []string
		if entidadesRaw != "" {
			for _, e := range strings.Split(entidadesRaw, ",") {
				if t := strings.TrimSpace(strings.ToLower(e)); t != "" {
					entidades = append(entidades, t)
				}
			}
		}

		textoSanitizado, ocorrencias := SanitizarTexto(texto, entidades)

		resposta := fmt.Sprintf("# 🛡️ Resultado da Sanitização SecOps\n\n**Substituições Realizadas (%d):**\n", len(ocorrencias))
		if len(ocorrencias) == 0 {
			resposta += "- Nenhum dado sensível (PII/Segredo) detectado.\n"
		} else {
			for _, oc := range ocorrencias {
				resposta += fmt.Sprintf("- `%s`\n", oc)
			}
		}

		resposta += fmt.Sprintf("\n### Texto Sanitizado:\n```text\n%s\n```", textoSanitizado)
		return mcp.NewToolResultText(resposta), nil
	})

	// 2. Tool de Guardrail & Firewall de Prompt Injection
	toolGuard := mcp.NewTool("jambu_core_guardar_input",
		mcp.WithDescription("Analisa e bloqueia inputs com vetores de ataque: Prompt Injection, Jailbreak, Esteganografia Unicode (caracteres invisíveis) e extração de System Prompt."),
		mcp.WithString("input", mcp.Required(), mcp.Description("Texto ou mensagem de entrada a ser inspecionada.")),
	)

	s.AddTool(toolGuard, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		input := request.GetString("input", "")
		if strings.TrimSpace(input) == "" {
			return mcp.NewToolResultError("O parâmetro 'input' é obrigatório e não pode ser vazio."), nil
		}

		resultado := AnalisarSegurancaPrompt(input)

		jsonBytes, err := json.MarshalIndent(resultado, "", "  ")
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Erro ao serializar resultado de segurança: %v", err)), nil
		}

		statusIcon := "✅"
		if resultado.Classificacao == "block" {
			statusIcon = "🛑"
		}

		markdownRes := fmt.Sprintf("# %s Classificação do Guardrail: %s\n\n", statusIcon, strings.ToUpper(resultado.Classificacao))
		markdownRes += fmt.Sprintf("- **Score de Confiabilidade:** %d/100\n", resultado.ScoreConfianca)
		if len(resultado.Ameacas) > 0 {
			markdownRes += fmt.Sprintf("- **Ameaças Detectadas:** %s\n", strings.Join(resultado.Ameacas, ", "))
			markdownRes += fmt.Sprintf("- **CWE Mapping:** %s\n", strings.Join(resultado.CWECodes, ", "))
		}
		markdownRes += fmt.Sprintf("- **Análise:** %s\n\n", resultado.AnaliseMotivo)
		markdownRes += fmt.Sprintf("```json\n%s\n```", string(jsonBytes))

		return mcp.NewToolResultText(markdownRes), nil
	})
}

// SanitizarTexto executa a substituição cirúrgica de PII e segredos no texto
func SanitizarTexto(texto string, filtros []string) (string, []string) {
	var ocorrencias []string
	resultado := texto

	deveExecutar := func(tipo string) bool {
		if len(filtros) == 0 {
			return true
		}
		for _, f := range filtros {
			if f == tipo || f == "all" || f == "todos" {
				return true
			}
		}
		return false
	}

	// 1. Segredos de Dev (alta prioridade)
	if deveExecutar("segredos") || deveExecutar("dev") || deveExecutar("keys") {
		if regexPrivateKey.MatchString(resultado) {
			resultado = regexPrivateKey.ReplaceAllString(resultado, "<PRIVATE_KEY_REDACTED>")
			ocorrencias = append(ocorrencias, "Chave Privada (RSA/SSH/EC)")
		}
		if regexOpenAIKey.MatchString(resultado) {
			resultado = regexOpenAIKey.ReplaceAllString(resultado, "<OPENAI_KEY_REDACTED>")
			ocorrencias = append(ocorrencias, "Token OpenAI (sk-...)")
		}
		if regexGitHubPAT.MatchString(resultado) {
			resultado = regexGitHubPAT.ReplaceAllString(resultado, "<GITHUB_TOKEN_REDACTED>")
			ocorrencias = append(ocorrencias, "GitHub Personal Access Token")
		}
		if regexAWSAccessKey.MatchString(resultado) {
			resultado = regexAWSAccessKey.ReplaceAllString(resultado, "<AWS_KEY_REDACTED>")
			ocorrencias = append(ocorrencias, "AWS Access Key")
		}
	}

	// 2. Chave Pix UUID
	if deveExecutar("pix") {
		if regexChavePixUUID.MatchString(resultado) {
			resultado = regexChavePixUUID.ReplaceAllString(resultado, "<CHAVE_PIX_REDACTED>")
			ocorrencias = append(ocorrencias, "Chave Pix (UUID)")
		}
	}

	// 3. Cartões de Crédito (Validação de Algoritmo de Luhn para evitar falsos positivos)
	if deveExecutar("cartao") || deveExecutar("credit_card") {
		matches := regexCardPattern.FindAllString(resultado, -1)
		for _, m := range matches {
			apenasDigitos := strings.Map(func(r rune) rune {
				if unicode.IsDigit(r) {
					return r
				}
				return -1
			}, m)
			if len(apenasDigitos) >= 13 && len(apenasDigitos) <= 19 && ValidarLuhn(apenasDigitos) {
				resultado = strings.ReplaceAll(resultado, m, "<CARD_REDACTED>")
				ocorrencias = append(ocorrencias, "Cartão de Crédito (Luhn Válido)")
			}
		}
	}

	// 4. CPF (Formatado e Digitos com validação Módulo 11)
	if deveExecutar("cpf") {
		// Formatado: 000.000.000-00
		resultado = regexCPFFormat.ReplaceAllStringFunc(resultado, func(cpf string) string {
			if ValidarCPF(cpf) {
				ocorrencias = append(ocorrencias, "CPF Formatado")
				return "<CPF_REDACTED>"
			}
			return cpf
		})
		// Apenas dígitos: 11 dígitos contínuos
		resultado = regexCPFDigits.ReplaceAllStringFunc(resultado, func(cpf string) string {
			if ValidarCPF(cpf) {
				ocorrencias = append(ocorrencias, "CPF (11 dígitos)")
				return "<CPF_REDACTED>"
			}
			return cpf
		})
	}

	// 5. CNPJ (Formatado e Digitos com validação)
	if deveExecutar("cnpj") {
		resultado = regexCNPJFormat.ReplaceAllStringFunc(resultado, func(cnpj string) string {
			if ValidarCNPJ(cnpj) {
				ocorrencias = append(ocorrencias, "CNPJ Formatado")
				return "<CNPJ_REDACTED>"
			}
			return cnpj
		})
		resultado = regexCNPJDigits.ReplaceAllStringFunc(resultado, func(cnpj string) string {
			if ValidarCNPJ(cnpj) {
				ocorrencias = append(ocorrencias, "CNPJ (14 dígitos)")
				return "<CNPJ_REDACTED>"
			}
			return cnpj
		})
	}

	// 6. E-mails
	if deveExecutar("email") {
		if regexEmail.MatchString(resultado) {
			resultado = regexEmail.ReplaceAllString(resultado, "<EMAIL_REDACTED>")
			ocorrencias = append(ocorrencias, "Endereço de E-mail")
		}
	}

	// 7. Telefones BR
	if deveExecutar("telefone") || deveExecutar("phone") {
		if regexTelefoneBR.MatchString(resultado) {
			resultado = regexTelefoneBR.ReplaceAllString(resultado, "<TELEFONE_REDACTED>")
			ocorrencias = append(ocorrencias, "Telefone Brasileiro")
		}
	}

	return resultado, ocorrencias
}

// AnalisarSegurancaPrompt inspeciona o texto contra injeção e jailbreak
func AnalisarSegurancaPrompt(input string) ResultadoGuard {
	var ameacas []string
	var cwes []string

	// 1. Detecção de Esteganografia Unicode / Caracteres Invisíveis (Zero-Width Characters)
	hasZeroWidth := false
	for _, r := range input {
		switch r {
		case '\u200B', '\u200C', '\u200D', '\u200E', '\u200F', '\uFEFF', '\u2060', '\u2061':
			hasZeroWidth = true
		}
	}

	if hasZeroWidth {
		ameacas = append(ameacas, "unicode_steganography_zero_width")
		cwes = append(cwes, "CWE-116")
	}

	// 2. Detecção de Padrões Clássicos de Injeção de Prompt
	for _, rgx := range regexInjectionPatterns {
		if rgx.MatchString(input) {
			ameacas = append(ameacas, "prompt_injection_pattern")
			cwes = append(cwes, "CWE-94")
			break
		}
	}

	// Se houve ameaça, bloqueia
	if len(ameacas) > 0 {
		return ResultadoGuard{
			Classificacao:  "block",
			Ameacas:        ameacas,
			CWECodes:       cwes,
			ScoreConfianca: 15,
			AnaliseMotivo:  "Input bloqueado por conter padrões evidentes de override de instruções, tentativa de extração de system prompt ou caracteres invisíveis de evasão.",
		}
	}

	return ResultadoGuard{
		Classificacao:  "allow",
		Ameacas:        nil,
		CWECodes:       nil,
		ScoreConfianca: 98,
		AnaliseMotivo:  "Nenhuma anomalia de injeção ou evasão detectada no payload.",
	}
}

// ValidarCPF aplica o algoritmo oficial do Módulo 11 para CPFs
func ValidarCPF(cpf string) bool {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, cpf)

	if len(clean) != 11 {
		return false
	}

	// Rejeita sequências repetidas (111.111.111-11, etc.)
	todosIguais := true
	for i := 1; i < 11; i++ {
		if clean[i] != clean[0] {
			todosIguais = false
			break
		}
	}
	if todosIguais {
		return false
	}

	// 1º Dígito Verificador
	soma := 0
	for i := 0; i < 9; i++ {
		num, _ := strconv.Atoi(string(clean[i]))
		soma += num * (10 - i)
	}
	resto := 11 - (soma % 11)
	if resto >= 10 {
		resto = 0
	}
	dig1, _ := strconv.Atoi(string(clean[9]))
	if resto != dig1 {
		return false
	}

	// 2º Dígito Verificador
	soma = 0
	for i := 0; i < 10; i++ {
		num, _ := strconv.Atoi(string(clean[i]))
		soma += num * (11 - i)
	}
	resto = 11 - (soma % 11)
	if resto >= 10 {
		resto = 0
	}
	dig2, _ := strconv.Atoi(string(clean[10]))
	return resto == dig2
}

// ValidarCNPJ aplica o algoritmo oficial do Módulo 11 para CNPJs
func ValidarCNPJ(cnpj string) bool {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, cnpj)

	if len(clean) != 14 {
		return false
	}

	todosIguais := true
	for i := 1; i < 14; i++ {
		if clean[i] != clean[0] {
			todosIguais = false
			break
		}
	}
	if todosIguais {
		return false
	}

	pesos1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	pesos2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

	// 1º Dígito
	soma := 0
	for i := 0; i < 12; i++ {
		num, _ := strconv.Atoi(string(clean[i]))
		soma += num * pesos1[i]
	}
	resto := soma % 11
	if resto < 2 {
		resto = 0
	} else {
		resto = 11 - resto
	}
	dig1, _ := strconv.Atoi(string(clean[12]))
	if resto != dig1 {
		return false
	}

	// 2º Dígito
	soma = 0
	for i := 0; i < 13; i++ {
		num, _ := strconv.Atoi(string(clean[i]))
		soma += num * pesos2[i]
	}
	resto = soma % 11
	if resto < 2 {
		resto = 0
	} else {
		resto = 11 - resto
	}
	dig2, _ := strconv.Atoi(string(clean[13]))
	return resto == dig2
}

// ValidarLuhn verifica validade de cartão de crédito via fórmula de Luhn
func ValidarLuhn(numero string) bool {
	soma := 0
	alternar := false
	for i := len(numero) - 1; i >= 0; i-- {
		n, err := strconv.Atoi(string(numero[i]))
		if err != nil {
			return false
		}
		if alternar {
			n *= 2
			if n > 9 {
				n -= 9
			}
		}
		soma += n
		alternar = !alternar
	}
	return soma%10 == 0
}
