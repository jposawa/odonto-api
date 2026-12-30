package scheduling

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
)

const tokenBytes = 32

// NewToken cria o código que vai no link do paciente. Como não há login, o código é a única
// proteção: precisa ser impossível de adivinhar.
func NewToken() string {
	bytes := make([]byte, tokenBytes)
	// Desde o Go 1.24, rand.Read nunca devolve erro: se o sistema falhar, o programa para.
	_, _ = rand.Read(bytes)
	return base64.RawURLEncoding.EncodeToString(bytes)
}

// HashToken é a forma guardada no banco. Um hash rápido basta porque o token já é aleatório;
// para senhas escolhidas por pessoas, seria preciso um lento, como bcrypt.
func HashToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}
