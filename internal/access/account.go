package access

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Erros que fazem parte da regra. Quem chama compara com errors.Is.
var (
	ErrInvalidToken     = errors.New("login inválido ou vencido")
	ErrEmailNotVerified = errors.New("e-mail não verificado")
	ErrAccountDisabled  = errors.New("conta desativada")
	ErrEmailInUse       = errors.New("e-mail já ligado a outro login")
	ErrUserNotFound     = errors.New("usuário não encontrado")
)

// Identity é o que o provedor de login (hoje, o Firebase) garante sobre a pessoa.
type Identity struct {
	UID           string
	Email         string
	EmailVerified bool
	Name          string
}

type User struct {
	ID         string
	Name       string
	Email      string
	IsDisabled bool
}

// Membership é o vínculo de uma pessoa com uma clínica.
type Membership struct {
	ClinicID    string
	ClinicName  string
	Permissions Permissions
}

// Account é a pessoa que entrou, com tudo o que ela pode fazer.
type Account struct {
	User        User
	Memberships []Membership
}

// Can diz se a pessoa tem a permissão naquela clínica. A mesma pessoa pode ter permissões
// diferentes em cada clínica, então as duas informações andam sempre juntas.
func (a Account) Can(clinicID string, permission Permission) bool {
	for _, membership := range a.Memberships {
		if membership.ClinicID == clinicID {
			return membership.Permissions.Has(permission)
		}
	}
	return false
}

// Member é alguém da equipe, como aparece para quem administra a clínica.
type Member struct {
	ID          string
	Name        string
	Email       string
	Roles       []string
	Permissions Permissions
}

// Repository é o que este pacote precisa do banco, e nada além disso.
type Repository interface {
	// FindUser devolve ErrUserNotFound quando ninguém entrou ainda com esse login.
	FindUser(ctx context.Context, authUID string) (User, error)
	// LinkInvitedUser liga o login a quem foi convidado pelo e-mail e ainda não tinha entrado.
	// Devolve ErrUserNotFound quando não há convite.
	LinkInvitedUser(ctx context.Context, identity Identity) (User, error)
	// CreateUser devolve ErrEmailInUse quando o e-mail ou o login já existem.
	CreateUser(ctx context.Context, identity Identity) (User, error)
	// ListMemberships ignora os vínculos desativados.
	ListMemberships(ctx context.Context, userID string) ([]Membership, error)
	// ListMembers ignora os vínculos desativados.
	ListMembers(ctx context.Context, clinicID string) ([]Member, error)
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

// Enter encontra a conta de quem fez login. No primeiro acesso, aproveita o convite da clínica ou
// cria uma conta nova, que começa sem vínculo e, por isso, sem permissão nenhuma.
func (s *Service) Enter(ctx context.Context, identity Identity) (Account, error) {
	// Sem isso, alguém poderia criar um login com o e-mail de outra pessoa e tomar o convite dela.
	if !identity.EmailVerified || identity.Email == "" {
		return Account{}, ErrEmailNotVerified
	}
	identity.Email = strings.ToLower(identity.Email)

	user, err := s.findOrCreateUser(ctx, identity)
	if err != nil {
		return Account{}, fmt.Errorf("encontrar o usuário: %w", err)
	}
	if user.IsDisabled {
		return Account{}, ErrAccountDisabled
	}
	memberships, err := s.repository.ListMemberships(ctx, user.ID)
	if err != nil {
		return Account{}, fmt.Errorf("listar os vínculos: %w", err)
	}
	return Account{User: user, Memberships: memberships}, nil
}

func (s *Service) findOrCreateUser(ctx context.Context, identity Identity) (User, error) {
	user, err := s.repository.FindUser(ctx, identity.UID)
	if !errors.Is(err, ErrUserNotFound) {
		return user, err
	}
	user, err = s.repository.LinkInvitedUser(ctx, identity)
	if !errors.Is(err, ErrUserNotFound) {
		return user, err
	}
	if identity.Name == "" {
		identity.Name = identity.Email
	}
	user, err = s.repository.CreateUser(ctx, identity)
	if !errors.Is(err, ErrEmailInUse) {
		return user, err
	}
	// A tela costuma fazer várias chamadas ao abrir. Se outra criou a conta primeiro, ela já existe.
	user, findErr := s.repository.FindUser(ctx, identity.UID)
	if errors.Is(findErr, ErrUserNotFound) {
		return User{}, ErrEmailInUse
	}
	return user, findErr
}

// Members lista a equipe de uma clínica. Quem chama já conferiu a permissão.
func (s *Service) Members(ctx context.Context, clinicID string) ([]Member, error) {
	members, err := s.repository.ListMembers(ctx, clinicID)
	if err != nil {
		return nil, fmt.Errorf("listar a equipe: %w", err)
	}
	return members, nil
}
