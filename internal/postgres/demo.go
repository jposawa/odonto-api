package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CreateDemoClinic grava uma clínica fictícia. O e-mail recebido entra como Administração e
// Dentista, e uma segunda pessoa, inventada, como Recepção. Serve para desenvolver e testar
// enquanto não existe a tela de convite.
func CreateDemoClinic(ctx context.Context, pool *pgxpool.Pool, email string) (clinicID string, err error) {
	// Ou grava tudo, ou nada: se um passo falhar, BeginFunc desfaz os anteriores.
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO clinics (name) VALUES ('Clínica Sorriso') RETURNING id`,
		).Scan(&clinicID); err != nil {
			return err
		}
		if err := addDemoMember(ctx, tx, clinicID, email, email, "admin", "dentist"); err != nil {
			return err
		}
		return addDemoMember(ctx, tx, clinicID, "Bia Recepção", "bia@example.com", "reception")
	})
	if err != nil {
		return "", fmt.Errorf("criar a clínica de demonstração: %w", err)
	}
	return clinicID, nil
}

func addDemoMember(ctx context.Context, tx pgx.Tx, clinicID, name, email string, roleIDs ...string) error {
	_, err := tx.Exec(ctx,
		`WITH person AS (
		     INSERT INTO users (name, email) VALUES ($2, lower($3))
		     -- Quem já tem conta mantém os dados. O UPDATE só existe para RETURNING devolver o id.
		     ON CONFLICT (email) DO UPDATE SET email = excluded.email
		     RETURNING id
		 ), member AS (
		     INSERT INTO clinic_members (clinic_id, user_id) SELECT $1, id FROM person RETURNING id
		 )
		 INSERT INTO clinic_member_roles (member_id, role_id) SELECT id, unnest($4::text[]) FROM member`,
		clinicID, name, email, roleIDs)
	return err
}
