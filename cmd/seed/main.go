// Comando seed cria uma consulta fictícia e mostra como confirmá-la. Só para desenvolvimento.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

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

	demo, err := postgres.CreateDemo(ctx, pool, time.Now().Add(24*time.Hour).Truncate(time.Hour))
	if err != nil {
		return err
	}
	link := fmt.Sprintf("http://localhost:%s/v1/confirmations/%s", settings.Port, demo.Token)
	fmt.Println("Consulta criada para amanhã. Com a API rodando:")
	fmt.Println("  ver:      ", "curl", link)
	fmt.Println("  confirmar:", "curl -X POST", link+"/confirm")
	return nil
}
