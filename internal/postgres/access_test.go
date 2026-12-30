package postgres_test

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jposawa/odonto-api/internal/access"
	"github.com/jposawa/odonto-api/internal/postgres"
)

// newDatabase cria um schema só para o teste e apaga no fim. Assim, dá para usar o banco de
// desenvolvimento sem mexer nas tabelas dele.
func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("defina TEST_DATABASE_URL para testar com o banco")
	}
	schema := "test_" + strings.ToLower(rand.Text())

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

func exec(t *testing.T, pool *pgxpool.Pool, sql string, arguments ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, arguments...); err != nil {
		t.Fatal(err)
	}
}

func TestPermissionsInTheDatabaseMatchTheCode(t *testing.T) {
	pool := newDatabase(t)
	want := []string{
		string(access.ScheduleView), string(access.ScheduleManage),
		string(access.PatientsView), string(access.PatientsManage),
		string(access.ClinicalView), string(access.ClinicalManage),
		string(access.QuotesView), string(access.QuotesSend), string(access.QuotesManage),
		string(access.PaymentsView), string(access.PaymentsManage),
		string(access.TeamManage), string(access.ClinicManage),
	}
	slices.Sort(want)

	rows, err := pool.Query(t.Context(), "SELECT key FROM permissions")
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("banco: %v\ncódigo: %v", got, want)
	}
}

func TestInvitedPersonGetsTheSumOfPermissions(t *testing.T) {
	pool := newDatabase(t)
	clinicID, err := postgres.CreateDemoClinic(t.Context(), pool, "Dona@Example.com")
	if err != nil {
		t.Fatal(err)
	}
	service := access.NewService(postgres.NewAccess(pool))
	dona := access.Identity{UID: "uid-dona", Email: "dona@example.com", EmailVerified: true, Name: "Dona"}
	bia := access.Identity{UID: "uid-bia", Email: "bia@example.com", EmailVerified: true}

	account, err := service.Enter(t.Context(), dona)
	if err != nil {
		t.Fatal(err)
	}
	// clinical.view vem só do perfil Dentista, e team.manage só da Administração.
	if !account.Can(clinicID, access.ClinicalView) || !account.Can(clinicID, access.TeamManage) {
		t.Errorf("não somou os perfis: %+v", account.Memberships)
	}
	if permissions := account.Memberships[0].Permissions; len(slices.Compact(slices.Clone(permissions))) != len(permissions) {
		t.Errorf("permissões repetidas: %v", permissions)
	}

	account, err = service.Enter(t.Context(), bia)
	if err != nil {
		t.Fatal(err)
	}
	if account.User.Name != "Bia Recepção" {
		t.Errorf("nome = %q: um login sem nome não deveria apagar o do convite", account.User.Name)
	}
	if account.Can(clinicID, access.ClinicalView) || account.Can(clinicID, access.QuotesManage) {
		t.Errorf("a recepção recebeu permissões demais: %+v", account.Memberships)
	}

	// Uma permissão avulsa entra na soma, sem mudar o perfil.
	exec(t, pool, `INSERT INTO clinic_member_permissions (member_id, permission_key)
	               SELECT id, 'quotes.manage' FROM clinic_members WHERE user_id = $1`, account.User.ID)
	account, err = service.Enter(t.Context(), bia)
	if err != nil {
		t.Fatal(err)
	}
	if !account.Can(clinicID, access.QuotesManage) {
		t.Error("a permissão avulsa não valeu")
	}

	members, err := service.Members(t.Context(), clinicID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 2 || members[0].Name != "Bia Recepção" || !slices.Equal(members[1].Roles, []string{"Administração", "Dentista"}) {
		t.Errorf("equipe inesperada: %+v", members)
	}

	exec(t, pool, "UPDATE clinic_members SET disabled_at = now() WHERE user_id = $1", account.User.ID)
	account, err = service.Enter(t.Context(), bia)
	if err != nil || len(account.Memberships) != 0 {
		t.Errorf("quem saiu da equipe ainda tem vínculo: %+v, erro = %v", account.Memberships, err)
	}

	exec(t, pool, "UPDATE users SET disabled_at = now() WHERE id = $1", account.User.ID)
	if _, err := service.Enter(t.Context(), bia); !errors.Is(err, access.ErrAccountDisabled) {
		t.Errorf("erro = %v, esperado %v", err, access.ErrAccountDisabled)
	}
}

func TestNewPersonStartsWithoutPermissions(t *testing.T) {
	pool := newDatabase(t)
	service := access.NewService(postgres.NewAccess(pool))
	identity := access.Identity{UID: "uid", Email: "nova@example.com", EmailVerified: true}

	first, err := service.Enter(t.Context(), identity)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Enter(t.Context(), identity)
	if err != nil {
		t.Fatal(err)
	}
	if first.User.ID != second.User.ID || len(first.Memberships) != 0 {
		t.Errorf("primeiro acesso: %+v, segundo: %+v", first, second)
	}

	identity.UID = "outro-uid"
	if _, err := service.Enter(t.Context(), identity); !errors.Is(err, access.ErrEmailInUse) {
		t.Errorf("erro = %v, esperado %v", err, access.ErrEmailInUse)
	}
}
