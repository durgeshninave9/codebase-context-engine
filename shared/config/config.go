package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/thinkbattleground/cce/shared/logger"
)

// Config holds all config settings for CCE services.
type Config struct {
	Env         string        `yaml:"env" env:"APP_ENV" env-default:"development"`
	GRPCAddress string        `yaml:"grpc_address" env:"GRPC_ADDRESS" env-default:":50051"`
	HTTPAddress string        `yaml:"http_address" env:"HTTP_ADDRESS" env-default:":8080"`
	Logger      logger.Config `yaml:"logger"`
	Postgres    PostgresConfig `yaml:"postgres"`
	Neo4j       Neo4jConfig   `yaml:"neo4j"`
	OpenSearch  OpenSearchConfig `yaml:"opensearch"`
	Nats        NatsConfig    `yaml:"nats"`
	Otel        OtelConfig    `yaml:"otel"`
}

type PostgresConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Port     int    `yaml:"port" env:"DB_PORT" env-default:"5432"`
	User     string `yaml:"user" env:"DB_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD" env-default:"postgres"`
	Database string `yaml:"database" env:"DB_NAME" env-default:"cce"`
	SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE" env-default:"disable"`
}

type Neo4jConfig struct {
	URI      string `yaml:"uri" env:"NEO4J_URI" env-default:"neo4j://localhost:7687"`
	Username string `yaml:"username" env:"NEO4J_USERNAME" env-default:"neo4j"`
	Password string `yaml:"password" env:"NEO4J_PASSWORD" env-default:"password"`
}

type OpenSearchConfig struct {
	Addresses []string `yaml:"addresses" env:"OPENSEARCH_ADDRESSES" env-default:"http://localhost:9200"`
	Username  string   `yaml:"username" env:"OPENSEARCH_USERNAME" env-default:"admin"`
	Password  string   `yaml:"password" env:"OPENSEARCH_PASSWORD" env-default:"admin"`
}

type NatsConfig struct {
	URL string `yaml:"url" env:"NATS_URL" env-default:"nats://localhost:4222"`
}

type OtelConfig struct {
	ServiceName string `yaml:"service_name" env:"OTEL_SERVICE_NAME" env-default:"cce"`
	Endpoint    string `yaml:"endpoint" env:"OTEL_EXPORTER_OTLP_ENDPOINT" env-default:"localhost:4317"`
	Insecure    bool   `yaml:"insecure" env:"OTEL_EXPORTER_OTLP_INSECURE" env-default:"true"`
}

// Load reads config from file or environment variables.
func Load(configPath string) (*Config, error) {
	var cfg Config

	if configPath != "" {
		if _, err := os.Stat(configPath); err == nil {
			if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
				return nil, fmt.Errorf("failed to read config file: %w", err)
			}
			return &cfg, nil
		}
	}

	// Read environment variables directly if file doesn't exist
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("failed to read environment variables: %w", err)
	}

	return &cfg, nil
}
