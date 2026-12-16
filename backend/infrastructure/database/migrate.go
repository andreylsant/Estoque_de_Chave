package database

import (
	"context"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/andreylsant/estoque_de_chave/backend/migrations"
	"gorm.io/gorm"
)

const migrationLockKey int64 = 724193640218

// Migrate applies each embedded SQL migration once, in filename order.
func Migrate(ctx context.Context, db *gorm.DB) error {
	if ctx == nil {
		return fmt.Errorf("contexto das migrations não informado")
	}
	if db == nil {
		return fmt.Errorf("conexão do banco não informada")
	}
	db = db.WithContext(ctx)
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", migrationLockKey).Error; err != nil {
			return fmt.Errorf("bloquear inicialização do controle de migrations: %w", err)
		}
		if err := tx.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`).Error; err != nil {
			return fmt.Errorf("inicializar controle de migrations: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("criar controle de migrations: %w", err)
	}

	files, err := fs.ReadDir(migrations.Files, ".")
	if err != nil {
		return fmt.Errorf("listar migrations: %w", err)
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			names = append(names, file.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		if err := applyMigration(ctx, db, name); err != nil {
			return err
		}
	}
	return nil
}

func applyMigration(ctx context.Context, db *gorm.DB, name string) error {
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("iniciar migration %s: %w", name, tx.Error)
	}
	defer tx.Rollback()

	if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", migrationLockKey).Error; err != nil {
		return fmt.Errorf("bloquear migration %s: %w", name, err)
	}
	var applied bool
	if err := tx.Raw("SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = ?)", name).Scan(&applied).Error; err != nil {
		return fmt.Errorf("verificar migration %s: %w", name, err)
	}
	if applied {
		return tx.Commit().Error
	}

	content, err := migrations.Files.ReadFile(name)
	if err != nil {
		return fmt.Errorf("ler migration %s: %w", name, err)
	}
	statements, err := splitSQLStatements(string(content))
	if err != nil {
		return fmt.Errorf("interpretar migration %s: %w", name, err)
	}
	for _, statement := range statements {
		if err := tx.Exec(statement).Error; err != nil {
			return fmt.Errorf("executar migration %s: %w", name, err)
		}
	}
	if err := tx.Exec("INSERT INTO schema_migrations (version) VALUES (?)", name).Error; err != nil {
		return fmt.Errorf("registrar migration %s: %w", name, err)
	}
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("confirmar migration %s: %w", name, err)
	}
	return nil
}

func splitSQLStatements(script string) ([]string, error) {
	var statements []string
	start := 0
	var dollarQuote string
	inSingle, inDouble, inLineComment := false, false, false
	blockCommentDepth := 0

	for i := 0; i < len(script); i++ {
		ch := script[i]
		if inLineComment {
			if ch == '\n' {
				inLineComment = false
			}
			continue
		}
		if blockCommentDepth > 0 {
			if i+1 < len(script) && script[i:i+2] == "/*" {
				blockCommentDepth++
				i++
			} else if i+1 < len(script) && script[i:i+2] == "*/" {
				blockCommentDepth--
				i++
			}
			continue
		}
		if dollarQuote != "" {
			if strings.HasPrefix(script[i:], dollarQuote) {
				i += len(dollarQuote) - 1
				dollarQuote = ""
			}
			continue
		}
		if inSingle {
			if ch == '\'' {
				if i+1 < len(script) && script[i+1] == '\'' {
					i++
				} else {
					inSingle = false
				}
			}
			continue
		}
		if inDouble {
			if ch == '"' {
				if i+1 < len(script) && script[i+1] == '"' {
					i++
				} else {
					inDouble = false
				}
			}
			continue
		}

		if i+1 < len(script) && script[i:i+2] == "--" {
			inLineComment = true
			i++
			continue
		}
		if i+1 < len(script) && script[i:i+2] == "/*" {
			blockCommentDepth = 1
			i++
			continue
		}
		switch ch {
		case '\'':
			inSingle = true
		case '"':
			inDouble = true
		case '$':
			if tag, end := dollarTagAt(script, i); tag != "" {
				dollarQuote = tag
				i = end
			}
		case ';':
			if statement := strings.TrimSpace(script[start:i]); statement != "" {
				statements = append(statements, statement)
			}
			start = i + 1
		}
	}

	if inSingle || inDouble || blockCommentDepth > 0 || dollarQuote != "" {
		return nil, fmt.Errorf("script SQL contém uma string ou comentário não terminado")
	}
	if statement := strings.TrimSpace(script[start:]); statement != "" {
		statements = append(statements, statement)
	}
	return statements, nil
}

func dollarTagAt(script string, start int) (string, int) {
	for end := start + 1; end < len(script); end++ {
		if script[end] == '$' {
			tagBody := script[start+1 : end]
			for i := 0; i < len(tagBody); i++ {
				ch := tagBody[i]
				if !(ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || i > 0 && ch >= '0' && ch <= '9') {
					return "", start
				}
			}
			return script[start : end+1], end
		}
		if !(script[end] == '_' || script[end] >= 'a' && script[end] <= 'z' || script[end] >= 'A' && script[end] <= 'Z' || end > start+1 && script[end] >= '0' && script[end] <= '9') {
			return "", start
		}
	}
	return "", start
}
