// Package access guarda as regras de quem entra e do que cada pessoa pode fazer. Ele não conhece
// HTTP, Firebase nem banco de dados: quem precisa deles implementa as interfaces definidas aqui.
package access

import "slices"

// Permission é a peça básica da autorização. O código só pergunta por permissões. Perfis, como
// "Dentista", existem só no banco: são conjuntos prontos de permissões.
type Permission string

const (
	ScheduleView   Permission = "schedule.view"
	ScheduleManage Permission = "schedule.manage"
	PatientsView   Permission = "patients.view"
	PatientsManage Permission = "patients.manage"
	ClinicalView   Permission = "clinical.view"
	ClinicalManage Permission = "clinical.manage"
	QuotesView     Permission = "quotes.view"
	QuotesSend     Permission = "quotes.send"
	QuotesManage   Permission = "quotes.manage"
	PaymentsView   Permission = "payments.view"
	PaymentsManage Permission = "payments.manage"
	TeamManage     Permission = "team.manage"
	ClinicManage   Permission = "clinic.manage"
)

// Permissions é a lista final de uma pessoa em uma clínica: a soma dos perfis dela com as
// permissões avulsas.
type Permissions []Permission

func (p Permissions) Has(permission Permission) bool {
	return slices.Contains(p, permission)
}
