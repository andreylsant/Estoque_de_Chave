package gormrepo

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/andreylsant/estoque_de_chave/backend/application/usecase/service"
	domainuser "github.com/andreylsant/estoque_de_chave/backend/domain/user"
	"github.com/andreylsant/estoque_de_chave/backend/infrastructure/database"
	"github.com/andreylsant/estoque_de_chave/backend/infrastructure/security"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestBootstrapAndPasswordResetPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("defina TEST_DATABASE_URL para usar um banco PostgreSQL de teste descartável")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	if err := sqlDB.PingContext(ctx); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}

	users := NewUserRepository(db)
	userService := service.UserService{Users: users, Hasher: security.NewBcryptHasher()}
	start := make(chan struct{})
	type bootstrapResult struct {
		created bool
		err     error
	}
	results := make(chan bootstrapResult, 2)
	var wait sync.WaitGroup
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			created, err := userService.BootstrapInitialAdmin(ctx, "senha-inicial-integration")
			results <- bootstrapResult{created: created, err: err}
		}()
	}
	close(start)
	wait.Wait()
	close(results)
	createdCount := 0
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.created {
			createdCount++
		}
	}
	if createdCount != 1 {
		t.Fatalf("administradores criados em inicialização concorrente: %d", createdCount)
	}

	admin, err := users.GetByEmail(ctx, service.BootstrapAdminEmail)
	if err != nil {
		t.Fatal(err)
	}
	if err := security.NewBcryptHasher().Compare(admin.Password, "senha-inicial-integration"); err != nil {
		t.Fatalf("hash do administrador não validou: %v", err)
	}

	resets := NewPasswordResetRepository(db)
	now := time.Now()
	reset := &domainuser.PasswordReset{
		ID: "integration-reset-token", UserID: admin.ID, TokenHash: "hashed-reset-token",
		ExpiresAt: now.Add(time.Hour), CreatedAt: now,
	}
	if err := resets.Create(ctx, reset); err != nil {
		t.Fatal(err)
	}
	if err := resets.Consume(ctx, reset.TokenHash, "new-bcrypt-hash", now); err != nil {
		t.Fatal(err)
	}
	if err := resets.Consume(ctx, reset.TokenHash, "another-hash", now); !errors.Is(err, domainuser.ErrInvalidPasswordResetToken) {
		t.Fatalf("token reutilizado: erro=%v", err)
	}
	admin, err = users.GetByEmail(ctx, admin.Email)
	if err != nil {
		t.Fatal(err)
	}
	if admin.Password != "new-bcrypt-hash" {
		t.Fatalf("senha no banco não foi atualizada atomicamente: %q", admin.Password)
	}
}
