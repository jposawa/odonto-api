package scheduling_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jposawa/odonto-api/internal/scheduling"
)

var now = time.Date(2027, 1, 11, 9, 0, 0, 0, time.UTC)

// fakeRepository guarda uma única consulta na memória, no lugar do banco.
type fakeRepository struct {
	token        string
	confirmation scheduling.Confirmation
	updates      int
	// beforeUpdate simula algo que acontece entre a leitura e a gravação.
	beforeUpdate func(*scheduling.Confirmation)
}

func (r *fakeRepository) FindConfirmation(_ context.Context, hash []byte) (scheduling.Confirmation, error) {
	if string(hash) != string(scheduling.HashToken(r.token)) {
		return scheduling.Confirmation{}, scheduling.ErrLinkNotFound
	}
	return r.confirmation, nil
}

func (r *fakeRepository) ConfirmAppointment(context.Context, string) error {
	r.updates++
	if r.beforeUpdate != nil {
		r.beforeUpdate(&r.confirmation)
	}
	if r.confirmation.Status == scheduling.StatusScheduled {
		r.confirmation.Status = scheduling.StatusConfirmed
	}
	return nil
}

func newFake(status scheduling.Status, expiresAt time.Time) *fakeRepository {
	return &fakeRepository{
		token:        "token-valido",
		confirmation: scheduling.Confirmation{AppointmentID: "a1", Status: status, ExpiresAt: expiresAt},
	}
}

func newService(repository *fakeRepository) *scheduling.ConfirmationService {
	return scheduling.NewConfirmationService(repository, func() time.Time { return now })
}

func TestConfirm(t *testing.T) {
	tomorrow := now.Add(24 * time.Hour)

	tests := map[string]struct {
		token       string
		status      scheduling.Status
		expiresAt   time.Time
		wantErr     error
		wantUpdates int
	}{
		"confirma a consulta marcada":        {"token-valido", scheduling.StatusScheduled, tomorrow, nil, 1},
		"aceita repetir a confirmação":       {"token-valido", scheduling.StatusConfirmed, tomorrow, nil, 0},
		"recusa link desconhecido":           {"outro", scheduling.StatusScheduled, tomorrow, scheduling.ErrLinkNotFound, 0},
		"recusa link vencido":                {"token-valido", scheduling.StatusScheduled, now, scheduling.ErrLinkClosed, 0},
		"recusa consulta que foi desmarcada": {"token-valido", scheduling.StatusCancelled, tomorrow, scheduling.ErrLinkClosed, 0},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			repository := newFake(test.status, test.expiresAt)

			got, err := newService(repository).Confirm(t.Context(), test.token)

			if !errors.Is(err, test.wantErr) {
				t.Fatalf("erro = %v, esperado %v", err, test.wantErr)
			}
			if err == nil && got.Status != scheduling.StatusConfirmed {
				t.Errorf("status = %q, esperado %q", got.Status, scheduling.StatusConfirmed)
			}
			if repository.updates != test.wantUpdates {
				t.Errorf("gravações = %d, esperado %d", repository.updates, test.wantUpdates)
			}
		})
	}
}

func TestConfirmWhenClinicCancelsMeanwhile(t *testing.T) {
	repository := newFake(scheduling.StatusScheduled, now.Add(time.Hour))
	repository.beforeUpdate = func(c *scheduling.Confirmation) { c.Status = scheduling.StatusCancelled }

	_, err := newService(repository).Confirm(t.Context(), "token-valido")

	if !errors.Is(err, scheduling.ErrLinkClosed) {
		t.Fatalf("erro = %v, esperado %v", err, scheduling.ErrLinkClosed)
	}
}

func TestNewTokenIsUnique(t *testing.T) {
	if scheduling.NewToken() == scheduling.NewToken() {
		t.Fatal("dois tokens iguais")
	}
}
