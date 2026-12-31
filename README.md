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

## Como publicar

O arquivo `render.yaml` descreve o ambiente de testes (stage) no [Render](https://render.com), no plano
grátis. O Render monta a imagem do `Dockerfile` nos servidores dele, então não é preciso ter Docker no
computador.

1. No [Neon](https://neon.com), crie um projeto só para testes na região **US East (N. Virginia)**, a mesma
   do Render. O Neon tem São Paulo, mas o Render não, e cada chamada consulta o banco mais de uma vez:
   os dois precisam ficar perto um do outro.
2. No Render, escolha **New > Blueprint** e conecte este repositório, com a branch `dev`.
3. Preencha no painel `DATABASE_URL` (o endereço do Neon) e `FIREBASE_PROJECT_ID`.

A cada mudança na `dev`, o Render atualiza as tabelas e publica a nova versão. Para conferir, abra
`https://<nome do serviço>.onrender.com/healthz`: uma página vazia, com status 204, significa que está no
ar.

No plano grátis, a API desliga após 15 minutos sem uso e leva cerca de um minuto para voltar. Isso serve
para testar, não para atender pacientes.

| | Stage | Produção (ainda não criada) |
| --- | --- | --- |
| Branch | `dev` | `main` |
| Banco | projeto de testes no Neon | outro projeto no Neon, com outra senha |
| Sites em `ALLOWED_ORIGINS` | `dev`, `test` e o computador | só o site principal |

O código é o mesmo nos dois. O que muda são as variáveis de cada serviço, então o ambiente de testes nunca
recebe o endereço do banco de produção.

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
internal/httpapi/        rotas, JSON e quais sites podem chamar a API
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
