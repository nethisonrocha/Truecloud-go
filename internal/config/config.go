package config

import (
	"fmt"
	"os"
)

// Config centraliza parâmetros da aplicação com valores padrão locais para boot imediato.
type Config struct {
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	DBSSLMode   string
	RESTPort    string
	GraphQLPort string
	GRPCPort    string
}

// Load carrega variáveis de ambiente aplicando defaults seguros para execução local.
func Load() Config {
	return Config{
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		DBName:      getEnv("DB_NAME", "orders"),
		DBSSLMode:   getEnv("DB_SSLMODE", "disable"),
		RESTPort:    getEnv("REST_PORT", "8000"),
		GraphQLPort: getEnv("GRAPHQL_PORT", "8080"),
		GRPCPort:    getEnv("GRPC_PORT", "50051"),
	}
}

// PostgresDSN monta a string de conexão PostgreSQL.
func (c Config) PostgresDSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
