// Comando seed cria uma clínica fictícia e convida o seu e-mail. Só para desenvolvimento.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jposawa/odonto-api/internal/config"
	"github.com/jposawa/odonto-api/internal/postgres"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	if len(os.Args) != 2 || !strings.Contains(os.Args[1], "@") {
		return errors.New("diga o e-mail da sua conta do Google: go run ./cmd/seed voce@exemplo.com")
	}
	settings, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := postgres.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	clinicID, err := postgres.CreateDemoClinic(ctx, pool, os.Args[1])
	if err != nil {
		return err
	}
	fmt.Println("Clínica criada:", clinicID)
	fmt.Println("Entre com essa conta do Google para receber as permissões de Administração e Dentista.")
	return nil
}
