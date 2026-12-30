package postgres_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jposawa/odonto-api/internal/postgres"
	"github.com/jposawa/odonto-api/internal/scheduling"
)

// newDatabase cria um schema só para o teste e apaga no fim. Assim, dá para usar o banco de
// desenvolvimento sem mexer nas tabelas dele.
func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("defina TEST_DATABASE_URL para testar com o banco")
	}
	schema := "test_" + strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(scheduling.NewToken()))

	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	identifier := pgx.Identifier{schema}.Sanitize()
	t.Cleanup(func() {
		// t.Context() já foi cancelado quando a limpeza roda.
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA IF EXISTS "+identifier+" CASCADE"); err != nil {
			t.Errorf("apagar o schema do teste: %v", err)
		}
		pool.Close()
	})
	if _, err := pool.Exec(t.Context(), "CREATE SCHEMA "+identifier); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestConfirmations(t *testing.T) {
	pool := newDatabase(t)
	ctx := t.Context()
	startsAt := time.Now().Add(24 * time.Hour).Truncate(time.Second)

	demo, err := postgres.CreateDemo(ctx, pool, startsAt)
	if err != nil {
		t.Fatal(err)
	}
	repository := postgres.NewConfirmations(pool)

	found, err := repository.FindConfirmation(ctx, scheduling.HashToken(demo.Token))
	if err != nil {
		t.Fatal(err)
	}
	if found.PatientName != "Marina Lopes" || found.Status != scheduling.StatusScheduled || !found.StartsAt.Equal(startsAt) {
		t.Fatalf("consulta inesperada: %+v", found)
	}

	if err := repository.ConfirmAppointment(ctx, found.AppointmentID); err != nil {
		t.Fatal(err)
	}
	found, err = repository.FindConfirmation(ctx, scheduling.HashToken(demo.Token))
	if err != nil {
		t.Fatal(err)
	}
	if found.Status != scheduling.StatusConfirmed {
		t.Errorf("status = %q, esperado %q", found.Status, scheduling.StatusConfirmed)
	}

	if _, err := repository.FindConfirmation(ctx, scheduling.HashToken("outro")); !errors.Is(err, scheduling.ErrLinkNotFound) {
		t.Errorf("erro = %v, esperado %v", err, scheduling.ErrLinkNotFound)
	}
}

func TestConfirmDoesNotReviveCancelledAppointment(t *testing.T) {
	pool := newDatabase(t)
	ctx := t.Context()
	demo, err := postgres.CreateDemo(ctx, pool, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "UPDATE appointments SET status = 'cancelled' WHERE id = $1", demo.AppointmentID); err != nil {
		t.Fatal(err)
	}
	repository := postgres.NewConfirmations(pool)

	if err := repository.ConfirmAppointment(ctx, demo.AppointmentID); err != nil {
		t.Fatal(err)
	}

	found, err := repository.FindConfirmation(ctx, scheduling.HashToken(demo.Token))
	if err != nil {
		t.Fatal(err)
	}
	if found.Status != scheduling.StatusCancelled {
		t.Errorf("status = %q, esperado %q", found.Status, scheduling.StatusCancelled)
	}
}
