// Comando api inicia o servidor.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jposawa/odonto-api/internal/access"
	"github.com/jposawa/odonto-api/internal/config"
	"github.com/jposawa/odonto-api/internal/firebaseauth"
	"github.com/jposawa/odonto-api/internal/httpapi"
	"github.com/jposawa/odonto-api/internal/postgres"
)

const shutdownTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("a API parou", "error", err)
		os.Exit(1)
	}
}

// run monta as peças de dentro para fora: banco, regras e rotas. É o único lugar que conhece
// todas elas.
func run(logger *slog.Logger) error {
	// O contexto termina com Ctrl+C ou quando a hospedagem pede para parar.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	settings, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := postgres.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	tokens, err := firebaseauth.New(ctx, settings.FirebaseProjectID)
	if err != nil {
		return err
	}
	if os.Getenv("FIREBASE_AUTH_EMULATOR_HOST") != "" {
		logger.Warn("usando o emulador do Firebase: qualquer login é aceito, nunca use em produção")
	}

	accounts := access.NewService(postgres.NewAccess(pool))
	server := &http.Server{
		Addr:              ":" + settings.Port,
		Handler:           httpapi.NewHandler(tokens, accounts, settings.AllowedOrigins, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}

	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	logger.Info("API no ar", "port", settings.Port)

	select {
	case err := <-failed:
		return fmt.Errorf("servidor: %w", err)
	case <-ctx.Done():
	}

	// Para de aceitar pedidos novos e espera os que já começaram.
	logger.Info("encerrando")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("encerrar o servidor: %w", err)
	}
	return nil
}
