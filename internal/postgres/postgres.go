// Package postgres guarda e busca os dados no Postgres, atendendo às interfaces das regras.
package postgres

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Connect abre o conjunto de conexões e confere se o banco responde.
func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("configurar o banco: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar ao banco: %w", err)
	}
	return pool, nil
}

// Migrate aplica as migrações que faltam, na ordem dos nomes dos arquivos.
func Migrate(ctx context.Context, pool *pgxpool.Pool) ([]*goose.MigrationResult, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("ler as migrações: %w", err)
	}
	database := stdlib.OpenDBFromPool(pool)
	defer func() { _ = database.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, database, files)
	if err != nil {
		return nil, fmt.Errorf("preparar as migrações: %w", err)
	}
	results, err := provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("aplicar as migrações: %w", err)
	}
	return results, nil
}
