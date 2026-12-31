package access_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jposawa/odonto-api/internal/access"
)

// fakeRepository guarda os usuários na memória, no lugar do banco. byUID são os que já entraram;
// invited, os convidados que ainda não.
type fakeRepository struct {
	access.Repository
	byUID       map[string]access.User
	invited     map[string]access.User
	memberships []access.Membership
	created     []access.Identity
	// beforeCreate simula outra chamada que chega um instante antes.
	beforeCreate func()
}

func (r *fakeRepository) FindUser(_ context.Context, uid string) (access.User, error) {
	user, ok := r.byUID[uid]
	if !ok {
		return access.User{}, access.ErrUserNotFound
	}
	return user, nil
}

func (r *fakeRepository) LinkInvitedUser(_ context.Context, identity access.Identity) (access.User, error) {
	user, ok := r.invited[identity.Email]
	if !ok {
		return access.User{}, access.ErrUserNotFound
	}
	return user, nil
}

func (r *fakeRepository) CreateUser(_ context.Context, identity access.Identity) (access.User, error) {
	if r.beforeCreate != nil {
		r.beforeCreate()
	}
	for _, user := range r.byUID {
		if user.Email == identity.Email {
			return access.User{}, access.ErrEmailInUse
		}
	}
	r.created = append(r.created, identity)
	return access.User{ID: "novo", Name: identity.Name, Email: identity.Email}, nil
}

func (r *fakeRepository) ListMemberships(context.Context, string) ([]access.Membership, error) {
	return r.memberships, nil
}

func TestEnter(t *testing.T) {
	bia := access.User{ID: "bia", Email: "bia@example.com"}
	disabled := access.User{ID: "ex", Email: "ex@example.com", IsDisabled: true}

	tests := map[string]struct {
		identity access.Identity
		wantUser string
		wantErr  error
	}{
		"quem já entrou":            {access.Identity{UID: "uid-bia", Email: "bia@example.com", EmailVerified: true}, "bia", nil},
		"convite, sem ligar caixa":  {access.Identity{UID: "x", Email: "Convidado@Example.com", EmailVerified: true}, "convidado", nil},
		"primeira vez, sem convite": {access.Identity{UID: "x", Email: "novo@example.com", EmailVerified: true}, "novo", nil},
		"e-mail não verificado":     {access.Identity{UID: "x", Email: "convidado@example.com"}, "", access.ErrEmailNotVerified},
		"sem e-mail":                {access.Identity{UID: "x", EmailVerified: true}, "", access.ErrEmailNotVerified},
		"conta desativada":          {access.Identity{UID: "uid-ex", Email: "ex@example.com", EmailVerified: true}, "", access.ErrAccountDisabled},
		"e-mail de outro login":     {access.Identity{UID: "x", Email: "bia@example.com", EmailVerified: true}, "", access.ErrEmailInUse},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			service := access.NewService(&fakeRepository{
				byUID:   map[string]access.User{"uid-bia": bia, "uid-ex": disabled},
				invited: map[string]access.User{"convidado@example.com": {ID: "convidado"}},
			})

			account, err := service.Enter(t.Context(), test.identity)

			if !errors.Is(err, test.wantErr) {
				t.Fatalf("erro = %v, esperado %v", err, test.wantErr)
			}
			if account.User.ID != test.wantUser {
				t.Errorf("usuário = %q, esperado %q", account.User.ID, test.wantUser)
			}
		})
	}
}

func TestEnterWhenAnotherCallCreatesTheAccountFirst(t *testing.T) {
	repository := &fakeRepository{byUID: map[string]access.User{}}
	repository.beforeCreate = func() {
		repository.byUID["uid"] = access.User{ID: "a", Email: "a@example.com"}
	}

	account, err := access.NewService(repository).Enter(t.Context(),
		access.Identity{UID: "uid", Email: "a@example.com", EmailVerified: true})

	if err != nil || account.User.ID != "a" {
		t.Fatalf("conta = %+v, erro = %v", account, err)
	}
}

func TestCanLooksOnlyAtTheGivenClinic(t *testing.T) {
	account := access.Account{Memberships: []access.Membership{
		{ClinicID: "a", Permissions: access.Permissions{access.ClinicalView}},
		{ClinicID: "b", Permissions: access.Permissions{access.PaymentsView}},
	}}
	tests := map[string]struct {
		clinicID   string
		permission access.Permission
		want       bool
	}{
		"tem na clínica":         {"a", access.ClinicalView, true},
		"tem, mas em outra":      {"b", access.ClinicalView, false},
		"clínica de que não é":   {"c", access.ClinicalView, false},
		"clínica vazia":          {"", access.ClinicalView, false},
		"não tem em nenhuma":     {"a", access.TeamManage, false},
		"permissão desconhecida": {"a", "clinical", false},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := account.Can(test.clinicID, test.permission); got != test.want {
				t.Errorf("Can = %v, esperado %v", got, test.want)
			}
		})
	}
}
