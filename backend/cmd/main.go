package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	ginhandler "github.com/andreylsant/estoque_de_chave/backend/adapters/ginhandler"
	handlechave "github.com/andreylsant/estoque_de_chave/backend/adapters/ginhandler/handle_chave"
	handleuser "github.com/andreylsant/estoque_de_chave/backend/adapters/ginhandler/handle_user"
	"github.com/andreylsant/estoque_de_chave/backend/adapters/notification"
	"github.com/andreylsant/estoque_de_chave/backend/adapters/persistence/gormrepo"
	"github.com/andreylsant/estoque_de_chave/backend/application/usecase/service"
	"github.com/andreylsant/estoque_de_chave/backend/infrastructure/database"
	"github.com/andreylsant/estoque_de_chave/backend/infrastructure/security"
	"github.com/andreylsant/estoque_de_chave/backend/token"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		log.Printf("falha ao iniciar KeyStock: %v", err)
		os.Exit(1)
	}
}

func run() error {
	// O arquivo .env é opcional: em hospedagem, as variáveis são configuradas no painel.
	if err := loadEnv(); err != nil {
		return fmt.Errorf("carregar arquivo .env: %w", err)
	}

	startupContext, cancelStartup := context.WithTimeout(context.Background(), 15*time.Second)
	db, err := database.ConectaDB(startupContext)
	cancelStartup()
	if err != nil {
		return fmt.Errorf("conectar e aplicar migrations do banco de dados: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("obter conexão SQL: %w", err)
	}
	defer sqlDB.Close()

	jwtService, err := token.NewServiceClaims(os.Getenv("JWT_SECRET"))
	if err != nil {
		return fmt.Errorf("configuração JWT inválida: %w", err)
	}

	hasher := security.NewBcryptHasher()
	userRepository := gormrepo.NewUserRepository(db)
	invitationRepository := gormrepo.NewInvitationRepository(db)
	userService := service.UserService{
		Users:       userRepository,
		Invitations: invitationRepository,
		Hasher:      hasher,
		Token:       jwtService,
	}
	bootstrapContext, cancelBootstrap := context.WithTimeout(context.Background(), 15*time.Second)
	created, err := userService.BootstrapInitialAdmin(bootstrapContext, os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"))
	cancelBootstrap()
	if err != nil {
		return fmt.Errorf("bootstrap do administrador: %w", err)
	}
	if created {
		slog.Info("Administrador inicial criado", "email", service.BootstrapAdminEmail)
	}

	resetSender, err := notification.NewSMTPSenderFromEnv()
	if err != nil {
		return fmt.Errorf("configuração SMTP inválida: %w", err)
	}
	if resetSender == nil {
		slog.Warn("SMTP não configurado; recuperação de senha ficará indisponível")
	}
	passwordResetService := service.PasswordResetService{
		Users:       userRepository,
		Resets:      gormrepo.NewPasswordResetRepository(db),
		Hasher:      hasher,
		Sender:      resetSender,
		FrontendURL: frontendURL(),
	}

	chaveRepository := gormrepo.NewDBDeChave(db)
	chaveService := service.Service{Repository: chaveRepository}
	chaveHandler := handlechave.Handle{Service: chaveService}
	userHandler := handleuser.Handle{Service: userService, PasswordResetService: passwordResetService}

	router := gin.Default()
	router.Use(ginhandler.RequestContext(30 * time.Second))
	router.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins(),
		AllowMethods:     []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.POST("/login", userHandler.Login)
	router.POST("/recuperar-senha", userHandler.RequestPasswordReset)
	router.POST("/redefinir-senha", userHandler.ResetPassword)
	router.POST("/criar-conta", func(c *gin.Context) {
		c.JSON(http.StatusGone, gin.H{"erro": "Cadastros públicos foram desativados. Solicite um convite."})
	})
	router.POST("/convites/:token/aceitar", userHandler.AcceptInvitation)

	conta := router.Group("/conta")
	conta.Use(ginhandler.AuthRequired(userRepository))
	conta.GET("", userHandler.CurrentUser)

	usuarios := router.Group("/usuarios")
	usuarios.Use(ginhandler.AuthRequired(userRepository))
	usuarios.Use(handleuser.RequireRole("administrador"))
	usuarios.GET("", userHandler.ListUsers)
	usuarios.POST("", userHandler.CreateInvitation)
	usuarios.PATCH("/:id/acesso", userHandler.UpdateAccess)

	convites := router.Group("/convites")
	convites.Use(ginhandler.AuthRequired(userRepository))
	convites.Use(handleuser.RequireRole("administrador"))
	convites.POST("", userHandler.CreateInvitation)
	convites.DELETE("/:id", userHandler.RevokeInvitation)

	// O frontend já envia o JWT no cabeçalho Authorization após o login.
	produtos := router.Group("/produtos")
	produtos.Use(ginhandler.AuthRequired(userRepository))
	produtos.GET("", chaveHandler.GetChave)
	produtos.POST("", handleuser.RequireRole("administrador"), chaveHandler.PostChave)
	produtos.PATCH("/:id/estoque", chaveHandler.MovimentarEstoque)
	produtos.PUT("/:id", handleuser.RequireRole("administrador"), chaveHandler.UpdateChave)
	produtos.DELETE("/:id", handleuser.RequireRole("administrador"), chaveHandler.DeleteChave)

	relatorios := router.Group("/relatorios")
	relatorios.Use(ginhandler.AuthRequired(userRepository))
	relatorios.Use(handleuser.RequireReportAccess())
	relatorios.GET("/estoque", chaveHandler.GetChave)

	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()
	signalContext, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()
	log.Printf("API iniciada na porta %s", port)
	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("iniciar servidor: %w", err)
		}
	case <-signalContext.Done():
		shutdownContext, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelShutdown()
		if err := server.Shutdown(shutdownContext); err != nil {
			_ = server.Close()
			return fmt.Errorf("encerrar servidor: %w", err)
		}
	}
	return nil
}

func loadEnv() error {
	candidates := []string{
		"estoque_de_chave/.env",
		"backend/cmd/.env",
		"cmd/.env",
		".env",
	}
	for _, path := range candidates {
		_, err := os.Stat(path)
		if err == nil {
			return godotenv.Load(path)
		}
		if !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func frontendURL() string {
	configured := strings.Split(os.Getenv("FRONTEND_URL"), ",")
	value := strings.TrimRight(strings.TrimSpace(configured[0]), "/")
	if value == "" {
		return "http://localhost:5173"
	}
	return value
}

func allowedOrigins() []string {
	origins := strings.TrimSpace(os.Getenv("FRONTEND_URL"))
	if origins == "" {
		return []string{"http://localhost:5173"}
	}

	parts := strings.Split(origins, ",")
	result := make([]string, 0, len(parts))
	for _, origin := range parts {
		if origin = strings.TrimSpace(origin); origin != "" {
			result = append(result, origin)
		}
	}
	return result
}
