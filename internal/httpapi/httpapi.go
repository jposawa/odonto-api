// Package httpapi traduz HTTP para chamadas às regras, e as respostas delas para JSON.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jposawa/odonto-api/internal/access"
)

// TokenVerifier confere o login que o frontend manda em cada chamada.
type TokenVerifier interface {
	// Verify devolve access.ErrInvalidToken quando o token não vale.
	Verify(ctx context.Context, idToken string) (access.Identity, error)
}

// Accounts é o que as rotas usam de access.Service.
type Accounts interface {
	Enter(ctx context.Context, identity access.Identity) (access.Account, error)
	Members(ctx context.Context, clinicID string) ([]access.Member, error)
}

type api struct {
	tokens   TokenVerifier
	accounts Accounts
	logger   *slog.Logger
}

// NewHandler monta as rotas da API. Cada rota declara aqui o que exige: nada, um login ou uma
// permissão na clínica do endereço. allowedOrigins são os sites que podem chamar a API pelo navegador.
func NewHandler(tokens TokenVerifier, accounts Accounts, allowedOrigins []string, logger *slog.Logger) http.Handler {
	a := &api{tokens: tokens, accounts: accounts, logger: logger}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /v1/me", a.withAccount(a.showMe))
	mux.HandleFunc("GET /v1/clinics/{clinicID}/members", a.withPermission(access.TeamManage, a.listMembers))
	return withCORS(allowedOrigins, mux)
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

var errForbidden = errors.New("sem permissão")

func (a *api) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, access.ErrInvalidToken):
		w.Header().Set("WWW-Authenticate", "Bearer")
		writeJSON(w, http.StatusUnauthorized, errorResponse{"invalid_token", "Entre de novo para continuar."})
	case errors.Is(err, access.ErrEmailNotVerified):
		writeJSON(w, http.StatusForbidden, errorResponse{"email_not_verified", "Confirme o seu e-mail antes de entrar."})
	case errors.Is(err, access.ErrAccountDisabled):
		writeJSON(w, http.StatusForbidden, errorResponse{"account_disabled", "Esta conta está desativada."})
	case errors.Is(err, access.ErrEmailInUse):
		writeJSON(w, http.StatusConflict, errorResponse{"email_in_use", "Este e-mail já está ligado a outro login."})
	case errors.Is(err, errForbidden):
		writeJSON(w, http.StatusForbidden, errorResponse{"forbidden", "Você não tem permissão para isso."})
	default:
		a.logger.ErrorContext(r.Context(), "falha na requisição", "route", r.Pattern, "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{"internal", "Algo deu errado. Tente de novo."})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// As respostas trazem dados pessoais: nenhum navegador ou proxy deve guardar.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	// O status já foi enviado; se a conexão cair aqui, não há mais o que responder.
	_ = json.NewEncoder(w).Encode(body)
}
