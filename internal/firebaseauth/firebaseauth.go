// Package firebaseauth confere, com a biblioteca oficial, se um login veio mesmo do Firebase.
package firebaseauth

import (
	"context"
	"errors"
	"fmt"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"

	"github.com/jposawa/odonto-api/internal/access"
)

type Verifier struct {
	client *auth.Client
}

// New só precisa do id do projeto. Conferir um token usa as chaves públicas do Google, então a API
// não guarda nenhuma credencial do Firebase.
func New(ctx context.Context, projectID string) (*Verifier, error) {
	if projectID == "" {
		return nil, errors.New("falta FIREBASE_PROJECT_ID: use o mesmo projeto do odonto-ui")
	}
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: projectID}, option.WithoutAuthentication())
	if err != nil {
		return nil, fmt.Errorf("configurar o Firebase: %w", err)
	}
	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("configurar o login do Firebase: %w", err)
	}
	return &Verifier{client: client}, nil
}

// Verify confere assinatura, validade e projeto do token, e devolve quem é a pessoa.
func (v *Verifier) Verify(ctx context.Context, idToken string) (access.Identity, error) {
	token, err := v.client.VerifyIDToken(ctx, idToken)
	if auth.IsIDTokenInvalid(err) {
		return access.Identity{}, access.ErrInvalidToken
	}
	// Outro erro é problema nosso, como não conseguir baixar as chaves do Google.
	if err != nil {
		return access.Identity{}, fmt.Errorf("conferir o login: %w", err)
	}

	// Um campo ausente vira vazio ou falso, e a regra de access recusa.
	email, _ := token.Claims["email"].(string)
	isVerified, _ := token.Claims["email_verified"].(bool)
	name, _ := token.Claims["name"].(string)
	return access.Identity{UID: token.UID, Email: email, EmailVerified: isVerified, Name: name}, nil
}
