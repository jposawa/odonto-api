// Comando migrate cria ou atualiza as tabelas do banco.
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jposawa/odonto-api/internal/config"
	"github.com/jposawa/odonto-api/internal/postgres"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := postgres.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	results, err := postgres.Migrate(ctx, pool)
	if err != nil {
		return err
	}
	for _, result := range results {
		fmt.Println("aplicada:", result.Source.Path)
	}
	fmt.Println("Banco em dia.")
	return nil
}
