package database

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/andreylsant/estoque_de_chave/backend/migrations"
)

func TestSplitSQLStatementsPreservesDollarQuotedBlocks(t *testing.T) {
	script, err := migrations.Files.ReadFile("0001_stage2_users_rbac.sql")
	if err != nil {
		t.Fatal(err)
	}
	statements, err := splitSQLStatements(string(script))
	if err != nil {
		t.Fatal(err)
	}
	if len(statements) != 3 {
		t.Fatalf("quantidade de statements = %d, esperado 3", len(statements))
	}
	if !strings.Contains(statements[2], "DO $$") || !strings.Contains(statements[2], "END $$") {
		t.Fatalf("bloco DO foi dividido incorretamente: %q", statements[2])
	}
}

func TestSplitSQLStatementsHandlesQuotedSemicolons(t *testing.T) {
	statements, err := splitSQLStatements(`SELECT ';'; /* ; */ SELECT "a;"; -- ;
SELECT $tag$; inside$tag$;`)
	if err != nil {
		t.Fatal(err)
	}
	if len(statements) != 3 {
		t.Fatalf("quantidade de statements = %d, esperado 3", len(statements))
	}
}

func TestConectaDBReportsConnectionFailures(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgresql://invalid:invalid@127.0.0.1:1/keystock?sslmode=disable")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := ConectaDB(ctx); err == nil {
		t.Fatal("conexão indisponível foi reportada como sucesso")
	}
}

func TestConnectWithIndividualPostgresVariablesIntegration(t *testing.T) {
	testDSN := os.Getenv("TEST_DATABASE_URL")
	if testDSN == "" {
		t.Skip("defina TEST_DATABASE_URL para usar um banco PostgreSQL de teste descartável")
	}
	parsed, err := url.Parse(testDSN)
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	values := map[string]string{
		"DATABASE_URL":      "",
		"POSTGRES_USER":     parsed.User.Username(),
		"POSTGRES_PASSWORD": password,
		"POSTGRES_DB":       strings.TrimPrefix(parsed.Path, "/"),
		"DB_HOST":           parsed.Hostname(),
		"DB_PORT":           parsed.Port(),
		"DB_SSLMODE":        parsed.Query().Get("sslmode"),
	}
	previous := make(map[string]string, len(values))
	wasSet := make(map[string]bool, len(values))
	for key, value := range values {
		previous[key], wasSet[key] = os.LookupEnv(key)
		if err := os.Setenv(key, value); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for key := range values {
			if wasSet[key] {
				_ = os.Setenv(key, previous[key])
			} else {
				_ = os.Unsetenv(key)
			}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := ConectaDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if !db.Migrator().HasTable("password_resets") {
		t.Fatal("tabela password_resets não foi criada pela configuração individual")
	}
}

func TestConnectAndMigratePostgresIntegration(t *testing.T) {
	testDSN := os.Getenv("TEST_DATABASE_URL")
	if testDSN == "" {
		t.Skip("defina TEST_DATABASE_URL para usar um banco PostgreSQL de teste descartável")
	}

	previousDSN, hadDSN := os.LookupEnv("DATABASE_URL")
	if err := os.Setenv("DATABASE_URL", testDSN); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if hadDSN {
			_ = os.Setenv("DATABASE_URL", previousDSN)
		} else {
			_ = os.Unsetenv("DATABASE_URL")
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := ConectaDB(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("segunda execução idempotente: %v", err)
	}
	for _, table := range []string{"users", "invitations", "chaves", "password_resets", "schema_migrations"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("tabela %q não foi criada", table)
		}
	}
}
