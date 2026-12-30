# Usado só pela hospedagem. No seu computador, use "go run ./cmd/api".

# 1ª etapa: compila. Fica de fora da imagem final.
FROM golang:1.27-alpine AS build
WORKDIR /src
# As bibliotecas vêm antes do código para só baixar de novo quando go.mod mudar.
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/migrate

# 2ª etapa: só os dois programas prontos, sem o Go nem o código.
FROM alpine:3.23
COPY --from=build /out/ /usr/local/bin/
USER nobody
# Atualiza as tabelas antes de iniciar. Se a migração falhar, a API não sobe e a hospedagem
# mantém a versão anterior no ar. O exec deixa a API receber o aviso de desligamento.
CMD ["sh", "-c", "migrate && exec api"]
