// internal/config/config.go
package config

import (
	"os"
	"strings"

	validator "github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"
	"github.com/knadh/koanf/providers/env"
	koanf "github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type Config struct {
	Database DatabaseConfig `koanf:"database" validate:"required"`
	Server   ServerConfig   `koanf:"server" validate:"required"`
	LLM      LLMConfig      `koanf:"llm" validate:"required"`
	Minio    MinioConfig    `koanf:"minio" validate:"required"`
}

type DatabaseConfig struct {
	Host            string `koanf:"host" validate:"required"`
	Port            int    `koanf:"port" validate:"required"`
	User            string `koanf:"user" validate:"required"`
	Password        string `koanf:"password"`
	Name            string `koanf:"name" validate:"required"`
	SSLMode         string `koanf:"ssl_mode" validate:"required"`
	MaxOpenConns    int    `koanf:"max_open_conns" validate:"required"`
	MaxIdleConns    int    `koanf:"max_idle_conns" validate:"required"`
	ConnMaxLifetime int    `koanf:"conn_max_lifetime" validate:"required"`
	ConnMaxIdleTime int    `koanf:"conn_max_idle_time" validate:"required"`
}

type ServerConfig struct {
	Port               string   `koanf:"port" validate:"required"`
	ReadTimeout        int      `koanf:"read_timeout" validate:"required"`
	WriteTimeout       int      `koanf:"write_timeout" validate:"required"`
	IdleTimeout        int      `koanf:"idle_timeout" validate:"required"`
	CORSAllowedOrigins []string `koanf:"cors_allowed_origins" validate:"required"`
}

type LLMConfig struct {
	APIKey  string `koanf:"api_key" validate:"required"`
	Model   string `koanf:"model" validate:"required"`
	BaseUrl string `koanf:"base_url"`
}

type MinioConfig struct {
	Endpoint   string `koanf:"endpoint" validate:"required"`
	AccessKey  string `koanf:"access_key" validate:"required"`
	SecretKey  string `koanf:"secret_key" validate:"required"`
	BucketName string `koanf:"bucket_name" validate:"required"`
}

func LoadConfig() (*Config, error) {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()
	k := koanf.New(".")

	// Load DATABASE_* environment variables
	err := k.Load(env.ProviderWithValue("DATABASE_", ".", func(key, value string) (string, any) {
		// Transform DATABASE_HOST -> database.host
		cleanKey := strings.TrimPrefix(key, "DATABASE_")
		return "database." + strings.ToLower(cleanKey), value
	}), nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not load database env variables")
	}

	// Load SERVER_* environment variables
	err = k.Load(env.ProviderWithValue("SERVER_", ".", func(key, value string) (string, any) {
		// Transform SERVER_PORT -> server.port
		cleanKey := strings.TrimPrefix(key, "SERVER_")
		return "server." + strings.ToLower(cleanKey), value
	}), nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not load server env variables")
	}

	// Load OPENAI_* environment variables
	err = k.Load(env.ProviderWithValue("OPENAI_", ".", func(key, value string) (string, any) {
		// Transform OPENAI_API_KEY -> llm.api_key
		cleanKey := strings.TrimPrefix(key, "OPENAI_")
		return "llm." + strings.ToLower(cleanKey), value
	}), nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not load llm env variables")
	}

	// Load MINIO_* environment variables (but also check BUCKET_*)
	err = k.Load(env.ProviderWithValue("MINIO_", ".", func(key, value string) (string, any) {
		cleanKey := strings.TrimPrefix(key, "MINIO_")
		return "minio." + strings.ToLower(cleanKey), value
	}), nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not load minio env variables")
	}

	// Load BUCKET_* environment variables (map to minio.*)
	err = k.Load(env.ProviderWithValue("BUCKET_", ".", func(key, value string) (string, any) {
		cleanKey := strings.TrimPrefix(key, "BUCKET_")
		// Map BUCKET_NAME -> minio.bucket_name
		// Map BUCKET_ACCESS_KEY -> minio.access_key
		// Map BUCKET_SECRET_KEY -> minio.secret_key (note the typo BUKCET in docker-compose)
		return "minio." + strings.ToLower(cleanKey), value
	}), nil)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not load bucket env variables")
	}

	mainConfig := &Config{}
	err = k.Unmarshal("", mainConfig)
	if err != nil {
		logger.Fatal().Err(err).Msg("could not unmarshal main config")
	}

	// Debug: Print loaded config (remove in production)
	logger.Debug().
		Str("db_host", mainConfig.Database.Host).
		Int("db_port", mainConfig.Database.Port).
		Str("minio_endpoint", mainConfig.Minio.Endpoint).
		Str("minio_bucket", mainConfig.Minio.BucketName).
		Msg("loaded configuration")

	validate := validator.New()
	err = validate.Struct(mainConfig)
	if err != nil {
		logger.Fatal().Err(err).Msg("config validation failed")
	}

	logger.Info().Msg("config validation passed")
	return mainConfig, nil
}
