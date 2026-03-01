# 1. Builder & Swag
FROM golang:1.25-alpine AS builder

WORKDIR /app


# Instala o swag CLI con antecedencias para evita fallback
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Cache de dependências
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Gera o Swagger ANTES do build
# O output vai para ./docs que será lido pelo seu código
RUN swag init -g ./cmd/api/main.go -o ./docs


# 2. Estágio de TESTE
# Se os testes falharem, o build trava aqui e economiza tempo
FROM builder AS tester
# RUN go test -v ./...
# RUN go test -v $(go list ./... | grep -v /docs)
RUN go test $(go list ./... | grep -v -E '/docs|/mocks|/examples')

# 3. Estágio de Compilação
FROM builder AS final-builder
WORKDIR /app
# Compilando para dentro da pasta atual para facilitar a cópia
RUN CGO_ENABLED=0 GOOS=linux go build -o todo-api ./cmd/api
# RUN CGO_ENABLED=0 GOOS=linux go build -o /todo-api ./cmd/api

# 4. Imagem de Produção (Runtime)
FROM alpine:3.20
WORKDIR /app

# 'final-builder' onde o arquivo realmente foi gerado
COPY --from=final-builder /app/todo-api .

# IMPORTANTE: Copie a pasta docs se sua API a carrega em runtime
COPY --from=builder /app/docs ./docs

EXPOSE 8003


# garantir que execute o arquivo no diretório atual
ENTRYPOINT ["./todo-api"]
# ENTRYPOINT ["/app/todo-api"]