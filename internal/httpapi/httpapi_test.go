package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jposawa/odonto-api/internal/access"
	"github.com/jposawa/odonto-api/internal/httpapi"
)

// fakeTokens aceita só o token "valido".
type fakeTokens struct{}

func (fakeTokens) Verify(_ context.Context, token string) (access.Identity, error) {
	if token != "valido" {
		return access.Identity{}, access.ErrInvalidToken
	}
	return access.Identity{UID: "uid"}, nil
}

type fakeAccounts struct {
	permissions access.Permissions
	err         error
}

func (f fakeAccounts) Enter(context.Context, access.Identity) (access.Account, error) {
	return access.Account{
		User:        access.User{ID: "u1", Name: "Bia", Email: "bia@example.com"},
		Memberships: []access.Membership{{ClinicID: "c1", ClinicName: "Sorriso", Permissions: f.permissions}},
	}, f.err
}

func (f fakeAccounts) Members(context.Context, string) ([]access.Member, error) {
	return []access.Member{{ID: "m1", Name: "Bia", Roles: []string{"Recepção"}, Permissions: f.permissions}}, nil
}

func request(t *testing.T, accounts fakeAccounts, authorization, path string) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs bytes.Buffer
	handler := httpapi.NewHandler(fakeTokens{}, accounts, nil, slog.New(slog.NewTextHandler(&logs, nil)))
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	if authorization != "" {
		r.Header.Set("Authorization", authorization)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, r)
	return recorder, logs.String()
}

func TestAccess(t *testing.T) {
	manager := fakeAccounts{permissions: access.Permissions{access.TeamManage}}
	reception := fakeAccounts{permissions: access.Permissions{access.ScheduleManage}}

	tests := map[string]struct {
		accounts      fakeAccounts
		authorization string
		path          string
		want          int
	}{
		"verificação de vida":      {manager, "", "/healthz", http.StatusNoContent},
		"sem login":                {manager, "", "/v1/me", http.StatusUnauthorized},
		"token inválido":           {manager, "Bearer outro", "/v1/me", http.StatusUnauthorized},
		"token sem Bearer":         {manager, "valido", "/v1/me", http.StatusUnauthorized},
		"com login":                {reception, "Bearer valido", "/v1/me", http.StatusOK},
		"equipe, com permissão":    {manager, "Bearer valido", "/v1/clinics/c1/members", http.StatusOK},
		"equipe, sem permissão":    {reception, "Bearer valido", "/v1/clinics/c1/members", http.StatusForbidden},
		"equipe de outra clínica":  {manager, "Bearer valido", "/v1/clinics/c2/members", http.StatusForbidden},
		"equipe, sem login":        {manager, "", "/v1/clinics/c1/members", http.StatusUnauthorized},
		"conta desativada":         {fakeAccounts{err: access.ErrAccountDisabled}, "Bearer valido", "/v1/me", http.StatusForbidden},
		"e-mail ligado a outro":    {fakeAccounts{err: access.ErrEmailInUse}, "Bearer valido", "/v1/me", http.StatusConflict},
		"falha do banco no acesso": {fakeAccounts{err: errors.New("x")}, "Bearer valido", "/v1/me", http.StatusInternalServerError},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			response, _ := request(t, test.accounts, test.authorization, test.path)
			if response.Code != test.want {
				t.Errorf("status = %d, esperado %d", response.Code, test.want)
			}
		})
	}
}

func TestMeListsPermissionsAndNotRoles(t *testing.T) {
	response, _ := request(t, fakeAccounts{permissions: access.Permissions{access.ScheduleView}}, "Bearer valido", "/v1/me")

	want := `{"id":"u1","name":"Bia","email":"bia@example.com",` +
		`"clinics":[{"id":"c1","name":"Sorriso","permissions":["schedule.view"]}]}`
	if got := strings.TrimSpace(response.Body.String()); got != want {
		t.Errorf("corpo = %s\nesperado %s", got, want)
	}
}

func TestInternalErrorStaysInTheLog(t *testing.T) {
	response, logs := request(t, fakeAccounts{err: errors.New("senha do banco")}, "Bearer valido", "/v1/me")

	if strings.Contains(response.Body.String(), "senha do banco") {
		t.Error("o erro interno vazou para a resposta")
	}
	if !strings.Contains(logs, "senha do banco") {
		t.Error("o erro interno não foi para o log")
	}
	if strings.Contains(logs, "valido") {
		t.Error("o token vazou para o log")
	}
}
