// Package config gerencia os caminhos vitais do ecossistema Jambu Core no Linux.
package config

import (
	"os"
	"path/filepath"
)

// Paths armazena todos os caminhos vitais do ecossistema Jambu Core no Linux
type Paths struct {
	JambuCoreDir           string // Caminho base: ~/Documentos/GitHub/projetos/jambu-core
	JambuCoreIADir         string // Camada de IA e Agentes: <JambuCoreDir>/agentes
	MemoriaPath            string // Master Ledger: <JambuCoreIADir>/memoria_lucy.md
	MemoriaOperacionalPath string // Resumo de sessão rápida (3KB): <JambuCoreIADir>/memoria_operacional.md
	MemoriaModularDir      string // Submódulos ADR 0003: <JambuCoreIADir>/memoria
	RoteamentoJSONPath     string // Perfis canônicos de triagem: <JambuCoreIADir>/perfis_roteamento.json
	CandidatoJSONPath      string // Dados estruturados ATS: <JambuCoreIADir>/candidato.json
	BackupScript           string // Script de backup: <JambuCoreDir>/backup_jambu_core.sh
	ReferenciasDir         string // Diretório de referências: <JambuCoreIADir>/referencias
	RelatoriosDir          string // Diretório único de relatórios: <JambuCoreDir>/relatorios
	PerfilPath             string // Perfil técnico: <JambuCoreIADir>/perfil.md
	CVDir                  string // Pasta de currículos: ~/Documentos/GitHub/projetos/cv-lucivaldo
	EstadosDir             string // Estados compactos e snapshots das tarefas: <JambuCoreIADir>/estado_tarefas
	ADRsDir                string // Diretório de Architecture Decision Records: <JambuCoreDir>/docs/adrs
	VaultDir               string // Segundo Cérebro Soberano: <JambuCoreDir>/vault
}

// GetPaths resolve dinamicamente a pasta home do usuário atual
func GetPaths() (*Paths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	jambuCore := os.Getenv("JAMBU_CORE")
	if jambuCore != "" {
		jambuCore = filepath.Clean(jambuCore)
		// #nosec G703 - validacao de existencia do diretorio de configuracao
		if _, err := os.Stat(jambuCore); err != nil {
			jambuCore = ""
		}
	}

	if jambuCore == "" {
		// Fallback portátil: se o executável estiver dentro de um repositório jambu-core (ex: <raiz>/jambu-mcp/jambu-mcp)
		if exe, err := os.Executable(); err == nil {
			cand := filepath.Clean(filepath.Dir(filepath.Dir(exe)))
			if _, err := os.Stat(filepath.Join(cand, "agentes")); err == nil {
				jambuCore = cand
			}
		}
	}

	if jambuCore == "" {
		jambuCore = filepath.Join(home, "Documentos", "GitHub", "projetos", "jambu-core")
		if _, err := os.Stat(jambuCore); os.IsNotExist(err) {
			altDocs := filepath.Join(home, "Documentos", "jambu-core")
			if _, err := os.Stat(altDocs); err == nil {
				jambuCore = altDocs
			} else {
				altGH := filepath.Join(home, "Documentos", "GitHub", "jambu-core")
				if _, err := os.Stat(altGH); err == nil {
					jambuCore = altGH
				}
			}
		}
	}

	agentes := filepath.Join(jambuCore, "agentes")

	cvDir := filepath.Join(home, "Documentos", "GitHub", "projetos", "cv-lucivaldo")
	if _, err := os.Stat(cvDir); os.IsNotExist(err) {
		altCV := filepath.Join(home, "Documentos", "cv-lucivaldo")
		if _, err := os.Stat(altCV); err == nil {
			cvDir = altCV
		} else {
			altDocuments := filepath.Join(home, "Documents", "cv-lucivaldo")
			if _, err := os.Stat(altDocuments); err == nil {
				cvDir = altDocuments
			}
		}
	}

	return &Paths{
		JambuCoreDir:           jambuCore,
		JambuCoreIADir:         agentes,
		MemoriaPath:            filepath.Join(agentes, "memoria_lucy.md"),
		MemoriaOperacionalPath: filepath.Join(agentes, "memoria_operacional.md"),
		MemoriaModularDir:      filepath.Join(agentes, "memoria"),
		RoteamentoJSONPath:     filepath.Join(agentes, "perfis_roteamento.json"),
		CandidatoJSONPath:      filepath.Join(agentes, "candidato.json"),
		BackupScript:           filepath.Join(jambuCore, "backup_jambu_core.sh"),
		ReferenciasDir:         filepath.Join(agentes, "referencias"),
		RelatoriosDir:          filepath.Join(jambuCore, "relatorios"),
		PerfilPath:             filepath.Join(agentes, "perfil.md"),
		CVDir:                  cvDir,
		EstadosDir:             filepath.Join(agentes, "estado_tarefas"),
		ADRsDir:                filepath.Join(jambuCore, "docs", "adrs"),
		VaultDir:               filepath.Join(jambuCore, "vault"),
	}, nil
}
