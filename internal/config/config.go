package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type GRPCConfig interface {
	Address() string
}

type PGConfig interface {
	DSN() string
}

type grpcConfig struct {
	host string
	port string
}

func (g *grpcConfig) Address() string {
	return fmt.Sprintf("%s:%s", g.host, g.port)
}

type pgConfig struct {
	host     string
	port     string
	user     string
	password string
	dbname   string
}

func (p *pgConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		p.user, p.password, p.host, p.port, p.dbname,
	)
}

func Load(path string) (GRPCConfig, PGConfig, error) {
	if err := godotenv.Load(path); err != nil {
		return nil, nil, fmt.Errorf("error loading .env file")
	}

	grpcCfg := &grpcConfig{
		host: getEnv("DB_HOST", "localhost"),
		port: getEnv("GRPC_PORT", "50051"),
	}

	pgCfg := &pgConfig{
		host:     getEnv("DB_HOST", "localhost"),
		port:     getEnv("DB_PORT", "5432"),
		user:     getEnv("DB_USER", ""),
		password: getEnv("DB_PASSWORD", ""),
		dbname:   getEnv("DB_NAME", ""),
	}

	return grpcCfg, pgCfg, nil
}

func getEnv(key string, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
