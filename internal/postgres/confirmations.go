package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jposawa/odonto-api/internal/postgres/db"
	"github.com/jposawa/odonto-api/internal/scheduling"
)

// Confirmations implementa scheduling.ConfirmationRepository.
type Confirmations struct {
	queries *db.Queries
}

// Não executa nada: faz o compilador avisar aqui se a interface mudar.
var _ scheduling.ConfirmationRepository = (*Confirmations)(nil)

func NewConfirmations(pool *pgxpool.Pool) *Confirmations {
	return &Confirmations{queries: db.New(pool)}
}

func (c *Confirmations) FindConfirmation(ctx context.Context, tokenHash []byte) (scheduling.Confirmation, error) {
	row, err := c.queries.GetConfirmation(ctx, tokenHash)
	// Traduz o erro do banco para o da regra, para o resto do código não depender do pgx.
	if errors.Is(err, pgx.ErrNoRows) {
		return scheduling.Confirmation{}, scheduling.ErrLinkNotFound
	}
	if err != nil {
		return scheduling.Confirmation{}, err
	}
	return scheduling.Confirmation{
		AppointmentID: row.AppointmentID,
		ClinicName:    row.ClinicName,
		Timezone:      row.Timezone,
		PatientName:   row.PatientName,
		Procedure:     row.Procedure,
		StartsAt:      row.StartsAt,
		Status:        scheduling.Status(row.Status),
		ExpiresAt:     row.ExpiresAt,
	}, nil
}

func (c *Confirmations) ConfirmAppointment(ctx context.Context, appointmentID string) error {
	return c.queries.ConfirmAppointment(ctx, appointmentID)
}
