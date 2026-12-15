// Package resources implementa os Recursos MCP (Model Context Protocol) nativos do Jambu Core.
package resources

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegistrarResources expõe documentos vitais do ecossistema como recursos nativos do protocolo MCP
func RegistrarResources(s *server.MCPServer, paths *config.Paths) {
	// 1. Recurso: Memória Contínua (jambu-core://memoria)
	resMemoria := mcp.NewResource("jambu-core://memoria", "Memória Contínua do Lucy",
		mcp.WithResourceDescription("Contexto vivo de longo prazo, histórico de decisões e preferências do desenvolvedor"),
		mcp.WithMIMEType("text/markdown"),
	)
	s.AddResource(resMemoria, func(_ context.Context, _ mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		// #nosec G304 - recurso institucional do jambu-core
		conteudo, err := os.ReadFile(filepath.Clean(paths.MemoriaPath))
		if err != nil {
			return nil, fmt.Errorf("erro ao carregar recurso jambu-core://memoria: %w", err)
		}
		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      "jambu-core://memoria",
				MIMEType: "text/markdown",
				Text:     string(conteudo),
			},
		}, nil
	})

	// 2. Recurso: Perfil Profissional (jambu-core://perfil)
	resPerfil := mcp.NewResource("jambu-core://perfil", "Perfil Profissional e Stacks",
		mcp.WithResourceDescription("Stacks dominadas, senioridade real (Júnior em transição) e diferenciais competitivos"),
		mcp.WithMIMEType("text/markdown"),
	)
	s.AddResource(resPerfil, func(_ context.Context, _ mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		// #nosec G304 - recurso institucional do jambu-core
		conteudo, err := os.ReadFile(filepath.Clean(paths.PerfilPath))
		if err != nil {
			return nil, fmt.Errorf("erro ao carregar recurso jambu-core://perfil: %w", err)
		}
		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      "jambu-core://perfil",
				MIMEType: "text/markdown",
				Text:     string(conteudo),
			},
		}, nil
	})

	// 3. Recurso: Políticas de Segurança (jambu-core://seguranca)
	caminhoSeg := filepath.Join(paths.JambuCoreIADir, "politicas_seguranca.md")
	resSeguranca := mcp.NewResource("jambu-core://seguranca", "Políticas de Segurança do Jambu Core",
		mcp.WithResourceDescription("Diretrizes mandatórias de sigilo de dados sensíveis e autorização em disco"),
		mcp.WithMIMEType("text/markdown"),
	)
	s.AddResource(resSeguranca, func(_ context.Context, _ mcp.ReadResourceRequest) ([]mcp.ResourceContents, error) {
		// #nosec G304 - recurso institucional do jambu-core
		conteudo, err := os.ReadFile(filepath.Clean(caminhoSeg))
		if err != nil {
			return nil, fmt.Errorf("erro ao carregar recurso jambu-core://seguranca: %w", err)
		}
		return []mcp.ResourceContents{
			mcp.TextResourceContents{
				URI:      "jambu-core://seguranca",
				MIMEType: "text/markdown",
				Text:     string(conteudo),
			},
		}, nil
	})
}
