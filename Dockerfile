# Estágio 1: compilação do binário de produção
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /ordersystem ./cmd/ordersystem

# Estágio de testes, usado só com --target test (não entra no docker compose up).
# gcc, musl-dev e CGO_ENABLED=1 são exigidos pelo detector de corrida (go test -race).
FROM builder AS test
RUN apk add --no-cache gcc musl-dev
ENV CGO_ENABLED=1

# Estágio 2: imagem final enxuta de execução
FROM alpine:3.21

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /ordersystem /app/ordersystem

EXPOSE 8000 8080 50051

ENTRYPOINT ["/app/ordersystem"]
