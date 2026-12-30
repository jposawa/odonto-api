package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jposawa/odonto-api/internal/httpapi"
	"github.com/jposawa/odonto-api/internal/scheduling"
)

const token = "token-secreto"

type fakeConfirmations struct{ err error }

func (f fakeConfirmations) Get(context.Context, string) (scheduling.Confirmation, error) {
	return scheduling.Confirmation{
		AppointmentID: "id-interno",
		PatientName:   "Marina Lopes",
		StartsAt:      time.Date(2027, 1, 11, 14, 0, 0, 0, time.FixedZone("", -3*60*60)),
		Status:        scheduling.StatusScheduled,
	}, f.err
}

func (f fakeConfirmations) Confirm(ctx context.Context, token string) (scheduling.Confirmation, error) {
	confirmation, err := f.Get(ctx, token)
	confirmation.Status = scheduling.StatusConfirmed
	return confirmation, err
}

func request(t *testing.T, method, path string, err error) (*httptest.ResponseRecorder, string) {
	t.Helper()
	var logs bytes.Buffer
	handler := httpapi.NewHandler(fakeConfirmations{err}, slog.New(slog.NewTextHandler(&logs, nil)))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, path, nil))
	return recorder, logs.String()
}

func TestStatusCodes(t *testing.T) {
	link := "/v1/confirmations/" + token
	tests := map[string]struct {
		method, path string
		err          error
		want         int
	}{
		"abre o link":         {http.MethodGet, link, nil, http.StatusOK},
		"confirma":            {http.MethodPost, link + "/confirm", nil, http.StatusOK},
		"link desconhecido":   {http.MethodGet, link, scheduling.ErrLinkNotFound, http.StatusNotFound},
		"link vencido":        {http.MethodPost, link + "/confirm", scheduling.ErrLinkClosed, http.StatusGone},
		"falha do banco":      {http.MethodGet, link, errors.New("sem conexão"), http.StatusInternalServerError},
		"abrir não confirma":  {http.MethodGet, link + "/confirm", nil, http.StatusMethodNotAllowed},
		"verificação de vida": {http.MethodGet, "/healthz", nil, http.StatusNoContent},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			response, _ := request(t, test.method, test.path, test.err)
			if response.Code != test.want {
				t.Errorf("status = %d, esperado %d", response.Code, test.want)
			}
		})
	}
}

func TestResponseShowsOnlyWhatThePatientNeeds(t *testing.T) {
	response, _ := request(t, http.MethodPost, "/v1/confirmations/"+token+"/confirm", nil)

	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["patientFirstName"] != "Marina" || body["startsAt"] != "2027-01-11T17:00:00Z" || body["status"] != "confirmed" {
		t.Errorf("corpo inesperado: %v", body)
	}
	for _, private := range []string{"Lopes", "id-interno"} {
		if strings.Contains(response.Body.String(), private) {
			t.Errorf("a resposta expõe %q", private)
		}
	}
}

func TestInternalErrorStaysInTheLogWithoutTheToken(t *testing.T) {
	response, logs := request(t, http.MethodGet, "/v1/confirmations/"+token, errors.New("senha do banco"))

	if strings.Contains(response.Body.String(), "senha do banco") {
		t.Error("o erro interno vazou para a resposta")
	}
	if !strings.Contains(logs, "senha do banco") {
		t.Error("o erro interno não foi para o log")
	}
	if strings.Contains(logs, token) {
		t.Error("o token vazou para o log")
	}
}
