package httpapi

import (
	"net/http"
	"strings"

	"github.com/jposawa/odonto-api/internal/access"
)

// accountHandler é uma rota que só roda para quem entrou. Receber a conta como parâmetro impede
// escrever uma rota protegida que se esqueça de conferir o login.
type accountHandler func(w http.ResponseWriter, r *http.Request, account access.Account)

// withAccount confere o login antes de chamar a rota.
func (a *api) withAccount(next accountHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, isBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !isBearer || token == "" {
			a.writeError(w, r, access.ErrInvalidToken)
			return
		}
		identity, err := a.tokens.Verify(r.Context(), token)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		account, err := a.accounts.Enter(r.Context(), identity)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		next(w, r, account)
	}
}

// withPermission também exige a permissão na clínica do endereço. A resposta é a mesma para uma
// clínica alheia e para uma que não existe, para ninguém descobrir quais existem.
func (a *api) withPermission(permission access.Permission, next accountHandler) http.HandlerFunc {
	return a.withAccount(func(w http.ResponseWriter, r *http.Request, account access.Account) {
		if !account.Can(r.PathValue("clinicID"), permission) {
			a.writeError(w, r, errForbidden)
			return
		}
		next(w, r, account)
	})
}
