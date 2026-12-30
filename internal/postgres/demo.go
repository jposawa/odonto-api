package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jposawa/odonto-api/internal/scheduling"
)

type Demo struct {
	AppointmentID string
	Token         string
}

// CreateDemo grava uma clínica fictícia com uma consulta e o link dela. Serve para desenvolver e
// testar enquanto não existem as rotas da clínica.
func CreateDemo(ctx context.Context, pool *pgxpool.Pool, startsAt time.Time) (Demo, error) {
	demo := Demo{Token: scheduling.NewToken()}

	// Ou grava tudo, ou nada: se um passo falhar, BeginFunc desfaz os anteriores.
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var clinicID, patientID string
		if err := tx.QueryRow(ctx,
			`INSERT INTO clinics (name) VALUES ('Clínica Sorriso') RETURNING id`,
		).Scan(&clinicID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO patients (clinic_id, name, phone)
			 VALUES ($1, 'Marina Lopes', '(88) 9 5555-0112') RETURNING id`, clinicID,
		).Scan(&patientID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO appointments (clinic_id, patient_id, procedure, starts_at)
			 VALUES ($1, $2, 'Restauração', $3) RETURNING id`, clinicID, patientID, startsAt,
		).Scan(&demo.AppointmentID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx,
			`INSERT INTO confirmation_links (token_hash, appointment_id, expires_at)
			 VALUES ($1, $2, $3)`, scheduling.HashToken(demo.Token), demo.AppointmentID, startsAt)
		return err
	})
	if err != nil {
		return Demo{}, fmt.Errorf("criar demonstração: %w", err)
	}
	return demo, nil
}
