package httpapi_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jposawa/odonto-api/internal/httpapi"
)

func TestCORS(t *testing.T) {
	const site = "https://site.example"
	handler := httpapi.NewHandler(fakeTokens{}, fakeAccounts{}, []string{site}, slog.New(slog.DiscardHandler))

	tests := map[string]struct {
		method      string
		origin      string
		isPreflight bool
		wantStatus  int
		wantOrigin  string
	}{
		"site liberado":                {http.MethodGet, site, false, http.StatusUnauthorized, site},
		"pergunta de site liberado":    {http.MethodOptions, site, true, http.StatusNoContent, site},
		"outro site":                   {http.MethodGet, "https://outro.example", false, http.StatusUnauthorized, ""},
		"pergunta de outro site":       {http.MethodOptions, "https://outro.example", true, http.StatusMethodNotAllowed, ""},
		"endereço parecido":            {http.MethodGet, site + ".outro.example", false, http.StatusUnauthorized, ""},
		"fora do navegador, sem site":  {http.MethodGet, "", false, http.StatusUnauthorized, ""},
		"OPTIONS que não é a pergunta": {http.MethodOptions, site, false, http.StatusMethodNotAllowed, site},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			r := httptest.NewRequestWithContext(t.Context(), test.method, "/v1/me", nil)
			if test.origin != "" {
				r.Header.Set("Origin", test.origin)
			}
			if test.isPreflight {
				r.Header.Set("Access-Control-Request-Method", http.MethodGet)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != test.wantStatus {
				t.Errorf("status = %d, esperado %d", w.Code, test.wantStatus)
			}
			if got := w.Header().Get("Access-Control-Allow-Origin"); got != test.wantOrigin {
				t.Errorf("site liberado = %q, esperado %q", got, test.wantOrigin)
			}
		})
	}
}
