# Odonto API

API em Go do sistema para consultório odontológico. O frontend é o `odonto-ui`.

**Ainda em construção.** Não use com dados de pacientes reais.

## Como rodar

Precisa do Go 1.27 ou mais novo. Não precisa de Docker.

1. Crie um projeto gratuito no [Neon](https://neon.com) e copie o endereço do banco, em **Connect**, com
   "Connection pooling" desligado.
2. Copie `.env.example` para `.env` e preencha. O endereço traz a senha do banco, então o `.env` não vai
   para o git.
3. Crie as tabelas, uma clínica fictícia com o seu e-mail e inicie a API:

```bash
go run ./cmd/migrate
go run ./cmd/seed voce@gmail.com
go run ./cmd/api
```

## Rotas

| Rota | Exige | O que devolve |
| --- | --- | --- |
| `GET /healthz` | nada | 204 se a API está no ar |
| `GET /v1/me` | login | quem entrou e as permissões em cada clínica |
| `GET /v1/clinics/{clinicID}/members` | `team.manage` | a equipe da clínica |

O login vai no cabeçalho `Authorization: Bearer <token do Firebase>`.

## Onde fica cada coisa

```
cmd/api/                 monta as peças e inicia o servidor
cmd/migrate/, cmd/seed/  criam as tabelas e os dados de teste
internal/access/         regras de quem entra e do que cada um pode
internal/firebaseauth/   confere o login no Firebase
internal/postgres/       consultas ao banco e migrações
internal/httpapi/        rotas e JSON
```

As regras não conhecem HTTP, Firebase nem banco. Elas dizem do que precisam com uma interface, e os
outros pacotes atendem.

O SQL fica em `internal/postgres/queries`, e o [sqlc](https://sqlc.dev) gera o Go em
`internal/postgres/db`. Depois de mudar o SQL:

```bash
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.32.0 generate
```

## Testes

```bash
go test ./...
```

Os testes do banco só rodam com `TEST_DATABASE_URL` definido. Eles criam um schema temporário e o apagam no
fim, sem mexer nas suas tabelas.

## Desenho do sistema

- [Fluxos e permissões](docs/fluxos-e-permissoes.md)
- [Modelo de dados](docs/modelo-de-dados.md)
