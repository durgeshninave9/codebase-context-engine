package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigLoadDefaults(t *testing.T) {
	cfg, err := Load("")
	require.NoError(t, err)

	assert.Equal(t, "development", cfg.Env)
	assert.Equal(t, ":50051", cfg.GRPCAddress)
	assert.Equal(t, "info", cfg.Logger.Level)
	assert.Equal(t, "localhost", cfg.Postgres.Host)
	assert.Equal(t, 5432, cfg.Postgres.Port)
	assert.Equal(t, "neo4j://localhost:7687", cfg.Neo4j.URI)
	assert.Equal(t, "nats://localhost:4222", cfg.Nats.URL)
}

func TestConfigEnvOverrides(t *testing.T) {
	// Set test environment variables
	os.Setenv("APP_ENV", "production")
	os.Setenv("GRPC_ADDRESS", ":9090")
	os.Setenv("DB_HOST", "db-prod.internal")
	os.Setenv("DB_PORT", "6543")

	defer func() {
		os.Unsetenv("APP_ENV")
		os.Unsetenv("GRPC_ADDRESS")
		os.Unsetenv("DB_HOST")
		os.Unsetenv("DB_PORT")
	}()

	cfg, err := Load("")
	require.NoError(t, err)

	assert.Equal(t, "production", cfg.Env)
	assert.Equal(t, ":9090", cfg.GRPCAddress)
	assert.Equal(t, "db-prod.internal", cfg.Postgres.Host)
	assert.Equal(t, 6543, cfg.Postgres.Port)
}
