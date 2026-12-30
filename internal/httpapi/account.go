package httpapi

import (
	"net/http"

	"github.com/jposawa/odonto-api/internal/access"
)

// Os tipos Response são o contrato com o frontend. Ficam separados dos tipos das regras para uma
// mudança interna não mudar o JSON sem querer, nem expor um campo a mais.

type meResponse struct {
	ID      string           `json:"id"`
	Name    string           `json:"name"`
	Email   string           `json:"email"`
	Clinics []clinicResponse `json:"clinics"`
}

// clinicResponse não traz o perfil de propósito: a tela também decide só pelas permissões.
type clinicResponse struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Permissions access.Permissions `json:"permissions"`
}

type membersResponse struct {
	Members []memberResponse `json:"members"`
}

type memberResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	// Roles são os nomes dos perfis, só para mostrar na tela.
	Roles       []string           `json:"roles"`
	Permissions access.Permissions `json:"permissions"`
}

func (a *api) showMe(w http.ResponseWriter, _ *http.Request, account access.Account) {
	clinics := make([]clinicResponse, len(account.Memberships))
	for i, membership := range account.Memberships {
		clinics[i] = clinicResponse{
			ID: membership.ClinicID, Name: membership.ClinicName, Permissions: membership.Permissions,
		}
	}
	writeJSON(w, http.StatusOK, meResponse{
		ID: account.User.ID, Name: account.User.Name, Email: account.User.Email, Clinics: clinics,
	})
}

func (a *api) listMembers(w http.ResponseWriter, r *http.Request, _ access.Account) {
	found, err := a.accounts.Members(r.Context(), r.PathValue("clinicID"))
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	members := make([]memberResponse, len(found))
	for i, member := range found {
		// Os campos são iguais, então a conversão é direta; o compilador reclama se mudarem.
		members[i] = memberResponse(member)
	}
	writeJSON(w, http.StatusOK, membersResponse{Members: members})
}
