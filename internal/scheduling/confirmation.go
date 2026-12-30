// Package scheduling guarda as regras da agenda. Ele não conhece HTTP nem banco de dados:
// quem precisa deles implementa as interfaces definidas aqui.
package scheduling

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type Status string

const (
	StatusScheduled Status = "scheduled"
	StatusConfirmed Status = "confirmed"
	StatusCancelled Status = "cancelled"
)

// Erros que fazem parte da regra. Quem chama compara com errors.Is.
var (
	ErrLinkNotFound = errors.New("link de confirmação não encontrado")
	ErrLinkClosed   = errors.New("link de confirmação não vale mais")
)

// Confirmation é o que o paciente vê ao abrir o link: a consulta e o que falta para mostrá-la.
type Confirmation struct {
	AppointmentID string
	ClinicName    string
	// Timezone é o fuso da clínica, para a tela mostrar a hora de lá, e não a do celular.
	Timezone    string
	PatientName string
	Procedure   string
	StartsAt    time.Time
	Status      Status
	ExpiresAt   time.Time
}

// ConfirmationRepository é o que este pacote precisa do banco, e nada além disso.
type ConfirmationRepository interface {
	// FindConfirmation devolve ErrLinkNotFound quando nenhum link tem esse hash.
	FindConfirmation(ctx context.Context, tokenHash []byte) (Confirmation, error)
	// ConfirmAppointment só altera consultas ainda não confirmadas. Se não houver o que
	// alterar, não faz nada e não devolve erro.
	ConfirmAppointment(ctx context.Context, appointmentID string) error
}

type ConfirmationService struct {
	repository ConfirmationRepository
	now        func() time.Time
}

// NewConfirmationService recebe o relógio de fora para os testes poderem escolher a hora.
func NewConfirmationService(repository ConfirmationRepository, now func() time.Time) *ConfirmationService {
	return &ConfirmationService{repository: repository, now: now}
}

// Get devolve a consulta do link, se ele ainda valer.
func (s *ConfirmationService) Get(ctx context.Context, token string) (Confirmation, error) {
	confirmation, err := s.repository.FindConfirmation(ctx, HashToken(token))
	if err != nil {
		return Confirmation{}, fmt.Errorf("buscar confirmação: %w", err)
	}
	if confirmation.Status == StatusCancelled || !s.now().Before(confirmation.ExpiresAt) {
		return Confirmation{}, ErrLinkClosed
	}
	return confirmation, nil
}

// Confirm confirma a consulta do link. Repetir o pedido dá o mesmo resultado, porque no celular
// é comum tocar duas vezes no botão ou a conexão cair antes da resposta.
func (s *ConfirmationService) Confirm(ctx context.Context, token string) (Confirmation, error) {
	confirmation, err := s.Get(ctx, token)
	if err != nil {
		return Confirmation{}, err
	}
	if confirmation.Status == StatusConfirmed {
		return confirmation, nil
	}
	if err := s.repository.ConfirmAppointment(ctx, confirmation.AppointmentID); err != nil {
		return Confirmation{}, fmt.Errorf("confirmar consulta: %w", err)
	}
	// Lê de novo em vez de supor: a clínica pode ter desmarcado no meio do caminho.
	return s.Get(ctx, token)
}
