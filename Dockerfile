# Estágio 1: compilação e suporte a testes sem exigir Go instalado na máquina local
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /ordersystem ./cmd/ordersystem

# Estágio 2: imagem final enxuta de execução
FROM alpine:3.21

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /ordersystem /app/ordersystem

EXPOSE 8000 8080 50051

ENTRYPOINT ["/app/ordersystem"]
