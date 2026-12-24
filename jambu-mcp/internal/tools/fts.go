// Package tools implementa busca full-text rankeada via SQLite FTS5 puro Go (modernc.org/sqlite, sem CGO).
package tools

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/luci-jr/jambu-mcp/internal/config"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	_ "modernc.org/sqlite"
)

const (
	ftsDefaultLimit = 10
	ftsMaxLimit     = 30
)

var (
	ftsMu      sync.Mutex
	ftsLastSig string
)

func caminhoBancoFTS(paths *config.Paths) string {
	if paths == nil || paths.JambuCoreIADir == "" {
		return ""
	}
	return filepath.Clean(filepath.Join(paths.JambuCoreIADir, "jambu_fts.db"))
}

// RegistrarToolFTS expõe a ferramenta jambu_core_buscar_fts (BM25 + SQLite FTS5 sem CGO).
func RegistrarToolFTS(s *server.MCPServer, paths *config.Paths) {
	toolFTS := mcp.NewTool("jambu_core_buscar_fts",
		mcp.WithDescription("Busca full-text ultra-rápida e rankeada (BM25 via SQLite FTS5 puro Go) sobre memoria_lucy.md, fatos bi-temporais, ADRs e Vault. Encontra nomes exatos, versões, tickets e trechos antigos com acentos ou sem acentos."),
		mcp.WithString("consulta", mcp.Required(), mcp.Description("Termos de busca (ex: 'evolution-go 0.7.2', 'prompt capsule', 'sqlite fts5')")),
		mcp.WithString("fonte", mcp.Description("Filtro opcional: 'todas' (padrão), 'memoria', 'adr', 'vault' ou 'fato'")),
		mcp.WithNumber("limite", mcp.Description("Máximo de resultados (padrão: 10, máximo: 30)")),
	)

	s.AddTool(toolFTS, func(_ context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		consulta, err := request.RequireString("consulta")
		if err != nil {
			return mcp.NewToolResultError("O parâmetro 'consulta' é obrigatório."), nil
		}
		fonte := strings.ToLower(strings.TrimSpace(request.GetString("fonte", "todas")))
		limite := int(request.GetFloat("limite", ftsDefaultLimit))
		if limite < 1 {
			limite = ftsDefaultLimit
		}
		if limite > ftsMaxLimit {
			limite = ftsMaxLimit
		}

		saida, err := buscarNoFTS(paths, consulta, fonte, limite)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		return mcp.NewToolResultText(saida), nil
	})
}

func sanitizarConsultaFTS(raw string) string {
	campos := strings.Fields(strings.TrimSpace(raw))
	if len(campos) == 0 {
		return ""
	}
	var termos []string
	for _, c := range campos {
		limpo := strings.ReplaceAll(c, `"`, "")
		limpo = strings.TrimSpace(limpo)
		if limpo != "" {
			termos = append(termos, `"`+limpo+`"`)
		}
	}
	return strings.Join(termos, " AND ")
}

func assinaturaFontesFTS(paths *config.Paths) string {
	var parts []string
	addStat := func(p string) {
		if p == "" {
			return
		}
		if st, err := os.Stat(filepath.Clean(p)); err == nil {
			parts = append(parts, fmt.Sprintf("%s:%d:%d", p, st.ModTime().UnixNano(), st.Size()))
		} else {
			parts = append(parts, p+":missing")
		}
	}
	addDir := func(dir string) {
		if dir == "" {
			return
		}
		_ = filepath.Walk(filepath.Clean(dir), func(p string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				if strings.HasPrefix(info.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(info.Name(), ".md") {
				parts = append(parts, fmt.Sprintf("%s:%d:%d", p, info.ModTime().UnixNano(), info.Size()))
			}
			return nil
		})
	}
	addStat(paths.MemoriaPath)
	addStat(caminhoStoreFatos(paths))
	addDir(paths.ADRsDir)
	addDir(paths.VaultDir)
	return strings.Join(parts, "|")
}

func abrirEAtualizarFTS(paths *config.Paths) (*sql.DB, error) {
	dbPath := caminhoBancoFTS(paths)
	if dbPath == "" {
		return nil, fmt.Errorf("diretório de memória do Jambu Core não configurado")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0750); err != nil {
		return nil, fmt.Errorf("erro criando diretório do índice FTS: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("erro abrindo banco FTS5: %w", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS fts_meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);
		CREATE VIRTUAL TABLE IF NOT EXISTS docs_fts USING fts5(
			doc_id UNINDEXED,
			source,
			title,
			body,
			tokenize='unicode61 remove_diacritics 2'
		);
	`)
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("erro inicializando schema FTS5: %w", err)
	}

	sig := assinaturaFontesFTS(paths)
	var storedSig string
	_ = db.QueryRow(`SELECT value FROM fts_meta WHERE key = 'sources_sig'`).Scan(&storedSig)
	if sig != "" && sig == storedSig && sig == ftsLastSig {
		return db, nil
	}

	if err := reindexarFTS(db, paths, sig); err != nil {
		_ = db.Close()
		return nil, err
	}
	ftsLastSig = sig
	return db, nil
}

func reindexarFTS(db *sql.DB, paths *config.Paths, sig string) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("erro iniciando transação FTS: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM docs_fts`); err != nil {
		return fmt.Errorf("erro limpando índice FTS: %w", err)
	}

	stmt, err := tx.Prepare(`INSERT INTO docs_fts (doc_id, source, title, body) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("erro preparando insert FTS: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	// 1. memoria_lucy.md (quebrado por seções '## ')
	if paths.MemoriaPath != "" {
		// #nosec G304 -- caminho controlado por config.Paths
		if raw, err := os.ReadFile(filepath.Clean(paths.MemoriaPath)); err == nil {
			for i, sec := range particionarMarkdownPorSecao(string(raw)) {
				docID := fmt.Sprintf("memoria:%d", i+1)
				_, _ = stmt.Exec(docID, "memoria", sec.titulo, sec.corpo)
			}
		}
	}

	// 2. docs/adrs/*.md
	indexarDiretorioMarkdownFTS(stmt, paths.ADRsDir, "adr")

	// 3. vault/**/*.md
	indexarDiretorioMarkdownFTS(stmt, paths.VaultDir, "vault")

	// 4. agentes/memoria_fatos.json
	if storePath := caminhoStoreFatos(paths); storePath != "" {
		if st, err := carregarStoreFatos(storePath); err == nil {
			for _, f := range st.Facts {
				title := fmt.Sprintf("%s.%s", f.Subject, f.Predicate)
				body := fmt.Sprintf("%s %s %s status:%s origem:%s %s", f.Subject, f.Predicate, f.Object, f.Status, f.SourceAgent, f.Evidence)
				_, _ = stmt.Exec("fato:"+f.ID, "fato", title, body)
			}
		}
	}

	if _, err := tx.Exec(`INSERT OR REPLACE INTO fts_meta (key, value) VALUES ('sources_sig', ?)`, sig); err != nil {
		return fmt.Errorf("erro gravando assinatura FTS: %w", err)
	}

	return tx.Commit()
}

type secaoMD struct {
	titulo string
	corpo  string
}

func particionarMarkdownPorSecao(raw string) []secaoMD {
	linhas := strings.Split(raw, "\n")
	var secs []secaoMD
	titulo := "Introdução"
	var buf []string
	flush := func() {
		corpo := strings.TrimSpace(strings.Join(buf, "\n"))
		if corpo != "" {
			secs = append(secs, secaoMD{titulo: titulo, corpo: corpo})
		}
		buf = buf[:0]
	}
	for _, l := range linhas {
		trim := strings.TrimSpace(l)
		if strings.HasPrefix(trim, "## ") {
			flush()
			titulo = strings.TrimSpace(strings.TrimPrefix(trim, "## "))
			continue
		}
		buf = append(buf, l)
	}
	flush()
	return secs
}

func indexarDiretorioMarkdownFTS(stmt *sql.Stmt, dir, source string) {
	if dir == "" {
		return
	}
	cleanDir := filepath.Clean(dir)
	_ = filepath.Walk(cleanDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".md") {
			return nil
		}
		// #nosec G304 G122 -- leitura restrita ao dir validado
		raw, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(cleanDir, path)
		if err != nil {
			rel = info.Name()
		}
		titulo := strings.TrimSuffix(rel, ".md")
		conteudo := string(raw)
		for _, linha := range strings.Split(conteudo, "\n") {
			t := strings.TrimSpace(linha)
			if strings.HasPrefix(t, "# ") {
				titulo = strings.TrimSpace(strings.TrimPrefix(t, "# "))
				break
			}
		}
		_, _ = stmt.Exec(source+":"+rel, source, titulo, conteudo)
		return nil
	})
}

func buscarNoFTS(paths *config.Paths, consulta, fonte string, limite int) (string, error) {
	match := sanitizarConsultaFTS(consulta)
	if match == "" {
		return "", fmt.Errorf("informe ao menos um termo de busca válido")
	}

	ftsMu.Lock()
	defer ftsMu.Unlock()

	db, err := abrirEAtualizarFTS(paths)
	if err != nil {
		return "", err
	}
	defer func() { _ = db.Close() }()

	query := `
		SELECT doc_id, source, title, snippet(docs_fts, 3, '»', '«', '...', 24)
		FROM docs_fts
		WHERE docs_fts MATCH ?
	`
	args := []any{match}
	if fonte != "" && fonte != "todas" && fonte != "todos" {
		query += ` AND source = ?`
		args = append(args, fonte)
	}
	query += ` ORDER BY bm25(docs_fts) LIMIT ?`
	args = append(args, limite)

	rows, err := db.Query(query, args...)
	if err != nil {
		return "", fmt.Errorf("erro executando busca FTS5: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var sb strings.Builder
	count := 0
	for rows.Next() {
		var docID, source, title, snip string
		if err := rows.Scan(&docID, &source, &title, &snip); err != nil {
			continue
		}
		count++
		snip = strings.ReplaceAll(strings.ReplaceAll(snip, "\n", " "), "\r", " ")
		sb.WriteString(fmt.Sprintf("%d. **[%s]** `%s` — %s\n   %s\n", count, source, docID, title, snip))
	}

	if count == 0 {
		return fmt.Sprintf("Nenhum resultado FTS5 encontrado para `%s` (fonte: `%s`).", consulta, fonte), nil
	}
	return fmt.Sprintf("### Busca FTS5 (BM25) — %d resultado(s) para `%s`\n\n%s", count, consulta, strings.TrimSpace(sb.String())), nil
}
