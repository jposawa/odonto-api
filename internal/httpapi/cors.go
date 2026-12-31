package httpapi

import (
	"net/http"
	"slices"
)

// withCORS diz ao navegador quais sites podem ler as respostas. Sem isso, ele bloqueia o odonto-ui,
// que fica em outro endereço. Não é o que protege os dados: quem faz isso é o login e a permissão.
func withCORS(allowedOrigins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A resposta muda conforme o site, então um cache não pode servir a de um para o outro.
		w.Header().Add("Vary", "Origin")
		origin := r.Header.Get("Origin")
		if !slices.Contains(allowedOrigins, origin) {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)

		// Antes de mandar o login, o navegador pergunta com OPTIONS se pode.
		isPreflight := r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != ""
		if !isPreflight {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")
		w.WriteHeader(http.StatusNoContent)
	})
}
