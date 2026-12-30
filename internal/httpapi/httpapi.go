// Package httpapi traduz HTTP para chamadas às regras, e as respostas delas para JSON.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jposawa/odonto-api/internal/scheduling"
)

// Confirmations é o que as rotas usam de scheduling.ConfirmationService.
type Confirmations interface {
	Get(ctx context.Context, token string) (scheduling.Confirmation, error)
	Confirm(ctx context.Context, token string) (scheduling.Confirmation, error)
}

// NewHandler monta as rotas da API.
func NewHandler(confirmations Confirmations, logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /v1/confirmations/{token}", confirmationHandler(confirmations.Get, logger))
	mux.HandleFunc("POST /v1/confirmations/{token}/confirm", confirmationHandler(confirmations.Confirm, logger))
	return mux
}

// confirmationResponse é o contrato com o frontend. Fica separado de scheduling.Confirmation para
// uma mudança interna não mudar o JSON sem querer, nem expor um campo a mais.
type confirmationResponse struct {
	ClinicName       string    `json:"clinicName"`
	Timezone         string    `json:"timezone"`
	PatientFirstName string    `json:"patientFirstName"`
	Procedure        string    `json:"procedure"`
	StartsAt         time.Time `json:"startsAt"`
	Status           string    `json:"status"`
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// confirmationHandler serve às duas rotas: elas só diferem na ação executada.
func confirmationHandler(
	action func(context.Context, string) (scheduling.Confirmation, error),
	logger *slog.Logger,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		confirmation, err := action(r.Context(), r.PathValue("token"))
		if err != nil {
			writeError(w, r, logger, err)
			return
		}
		firstName, _, _ := strings.Cut(confirmation.PatientName, " ")
		writeJSON(w, http.StatusOK, confirmationResponse{
			ClinicName:       confirmation.ClinicName,
			Timezone:         confirmation.Timezone,
			PatientFirstName: firstName,
			Procedure:        confirmation.Procedure,
			StartsAt:         confirmation.StartsAt.UTC(),
			Status:           string(confirmation.Status),
		})
	}
}

func writeError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	switch {
	case errors.Is(err, scheduling.ErrLinkNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{"link_not_found", "Este link não existe."})
	case errors.Is(err, scheduling.ErrLinkClosed):
		writeJSON(w, http.StatusGone, errorResponse{"link_closed", "Este link não vale mais."})
	default:
		// r.Pattern é a rota, sem o token: quem lê o log não pode conseguir abrir o link.
		logger.ErrorContext(r.Context(), "falha na requisição", "route", r.Pattern, "error", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{"internal", "Algo deu errado. Tente de novo."})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	// A resposta traz dados de saúde: nenhum navegador ou proxy deve guardar.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	// O status já foi enviado; se a conexão cair aqui, não há mais o que responder.
	_ = json.NewEncoder(w).Encode(body)
}
