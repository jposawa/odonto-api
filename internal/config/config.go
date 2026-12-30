// Package config lê as configurações do ambiente.
package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL       string
	FirebaseProjectID string
	Port              string
}

// Load lê as variáveis de ambiente e, se existir, o arquivo .env da pasta atual. Uma variável já
// definida no ambiente vence a do arquivo.
func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		// Sem repetir o erro original: ele pode citar uma linha do arquivo, com a senha.
		return Config{}, errors.New("o arquivo .env está com formato inválido")
	}
	config := Config{
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		FirebaseProjectID: os.Getenv("FIREBASE_PROJECT_ID"),
		Port:              os.Getenv("PORT"),
	}
	if config.DatabaseURL == "" {
		return Config{}, errors.New("falta DATABASE_URL: copie .env.example para .env e preencha")
	}
	if config.Port == "" {
		config.Port = "8080"
	}
	return config, nil
}
