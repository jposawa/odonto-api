package firebaseauth_test

import (
	"errors"
	"testing"

	"github.com/jposawa/odonto-api/internal/access"
	"github.com/jposawa/odonto-api/internal/firebaseauth"
)

func TestVerifyRefusesWhatIsNotAToken(t *testing.T) {
	verifier, err := firebaseauth.New(t.Context(), "projeto")
	if err != nil {
		t.Fatal(err)
	}
	// O segundo diz ser do projeto certo, mas não tem assinatura.
	unsigned := "eyJhbGciOiJub25lIn0.eyJhdWQiOiJwcm9qZXRvIiwic3ViIjoiYSJ9."
	for _, token := range []string{"qualquer coisa", unsigned} {
		if _, err := verifier.Verify(t.Context(), token); !errors.Is(err, access.ErrInvalidToken) {
			t.Errorf("token %q: erro = %v, esperado %v", token, err, access.ErrInvalidToken)
		}
	}
}

func TestNewRequiresTheProject(t *testing.T) {
	if _, err := firebaseauth.New(t.Context(), ""); err == nil {
		t.Fatal("aceitou ficar sem o projeto")
	}
}
