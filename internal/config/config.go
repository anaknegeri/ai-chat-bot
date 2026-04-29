package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	LLM      LLMConfig
	JWT      JWTConfig
}

type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type AppConfig struct {
	Name            string
	Env             string
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	Host        string
	Port        int
	Password    string
	DB          int
	DialTimeout time.Duration
	ReadTimeout time.Duration
	PoolSize    int
}

type LLMConfig struct {
	Provider         string
	Model            string
	BaseURL          string
	APIKey           string
	Temperature      float64
	MaxTokens        int
	Timeout          time.Duration
	DisableReasoning bool

	EmbeddingBaseURL string
	EmbeddingAPIKey  string
	EmbeddingModel   string
}

func Load() (*Config, error) {
	appPort, err := getEnvInt("APP_PORT", 8080)
	if err != nil {
		return nil, err
	}

	appReadTimeoutSec, err := getEnvInt("APP_READ_TIMEOUT_SEC", 30)
	if err != nil {
		return nil, err
	}

	appWriteTimeoutSec, err := getEnvInt("APP_WRITE_TIMEOUT_SEC", 30)
	if err != nil {
		return nil, err
	}

	appShutdownTimeoutSec, err := getEnvInt("APP_SHUTDOWN_TIMEOUT_SEC", 15)
	if err != nil {
		return nil, err
	}

	dbPort, err := getEnvInt("DB_PORT", 5432)
	if err != nil {
		return nil, err
	}

	dbMaxOpenConns, err := getEnvInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return nil, err
	}

	dbMaxIdleConns, err := getEnvInt("DB_MAX_IDLE_CONNS", 10)
	if err != nil {
		return nil, err
	}

	dbConnMaxLifetimeMin, err := getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 30)
	if err != nil {
		return nil, err
	}

	redisPort, err := getEnvInt("REDIS_PORT", 6379)
	if err != nil {
		return nil, err
	}

	redisDB, err := getEnvInt("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}

	redisDialTimeoutSec, err := getEnvInt("REDIS_DIAL_TIMEOUT_SEC", 5)
	if err != nil {
		return nil, err
	}

	redisReadTimeoutSec, err := getEnvInt("REDIS_READ_TIMEOUT_SEC", 3)
	if err != nil {
		return nil, err
	}

	redisPoolSize, err := getEnvInt("REDIS_POOL_SIZE", 20)
	if err != nil {
		return nil, err
	}

	llmTemperature, err := getEnvFloat64("LLM_TEMPERATURE", 0.2)
	if err != nil {
		return nil, err
	}

	llmMaxTokens, err := getEnvInt("LLM_MAX_TOKENS", 1024)
	if err != nil {
		return nil, err
	}

	llmTimeoutSec, err := getEnvInt("LLM_TIMEOUT_SEC", 30)
	if err != nil {
		return nil, err
	}

	llmDisableReasoning, err := getEnvBool("LLM_DISABLE_REASONING", false)
	if err != nil {
		return nil, err
	}

	jwtAccessTTLMin, err := getEnvInt("JWT_ACCESS_TTL_MIN", 15)
	if err != nil {
		return nil, err
	}

	jwtRefreshTTLDay, err := getEnvInt("JWT_REFRESH_TTL_DAY", 7)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		App: AppConfig{
			Name:            getEnv("APP_NAME", "ai-chat-bot"),
			Env:             getEnv("APP_ENV", "development"),
			Host:            getEnv("APP_HOST", "0.0.0.0"),
			Port:            appPort,
			ReadTimeout:     time.Duration(appReadTimeoutSec) * time.Second,
			WriteTimeout:    time.Duration(appWriteTimeoutSec) * time.Second,
			ShutdownTimeout: time.Duration(appShutdownTimeoutSec) * time.Second,
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            dbPort,
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "postgres"),
			Name:            getEnv("DB_NAME", "ai_chat_bot"),
			SSLMode:         getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    dbMaxOpenConns,
			MaxIdleConns:    dbMaxIdleConns,
			ConnMaxLifetime: time.Duration(dbConnMaxLifetimeMin) * time.Minute,
		},
		Redis: RedisConfig{
			Host:        getEnv("REDIS_HOST", "localhost"),
			Port:        redisPort,
			Password:    getEnv("REDIS_PASSWORD", ""),
			DB:          redisDB,
			DialTimeout: time.Duration(redisDialTimeoutSec) * time.Second,
			ReadTimeout: time.Duration(redisReadTimeoutSec) * time.Second,
			PoolSize:    redisPoolSize,
		},
		LLM: LLMConfig{
			Provider:         getEnv("LLM_PROVIDER", "openai"),
			Model:            getEnv("LLM_MODEL", "gpt-4o-mini"),
			BaseURL:          getEnv("LLM_BASE_URL", "https://api.openai.com/v1"),
			APIKey:           getEnv("LLM_API_KEY", ""),
			Temperature:      llmTemperature,
			MaxTokens:        llmMaxTokens,
			Timeout:          time.Duration(llmTimeoutSec) * time.Second,
			DisableReasoning: llmDisableReasoning,
			EmbeddingBaseURL: getEnv("LLM_EMBEDDING_BASE_URL", ""),
			EmbeddingAPIKey:  getEnv("LLM_EMBEDDING_API_KEY", ""),
			EmbeddingModel:   getEnv("LLM_EMBEDDING_MODEL", ""),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", ""),
			AccessTTL:  time.Duration(jwtAccessTTLMin) * time.Minute,
			RefreshTTL: time.Duration(jwtRefreshTTLDay) * 24 * time.Hour,
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}

	validAppEnvs := map[string]struct{}{
		"local":       {},
		"development": {},
		"staging":     {},
		"production":  {},
		"test":        {},
	}
	if _, ok := validAppEnvs[c.App.Env]; !ok {
		return fmt.Errorf("invalid APP_ENV: %s", c.App.Env)
	}

	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("APP_PORT must be between 1 and 65535")
	}
	if c.App.ReadTimeout <= 0 {
		return errors.New("APP_READ_TIMEOUT_SEC must be > 0")
	}
	if c.App.WriteTimeout <= 0 {
		return errors.New("APP_WRITE_TIMEOUT_SEC must be > 0")
	}
	if c.App.ShutdownTimeout <= 0 {
		return errors.New("APP_SHUTDOWN_TIMEOUT_SEC must be > 0")
	}

	if strings.TrimSpace(c.Database.Host) == "" {
		return errors.New("DB_HOST is required")
	}
	if c.Database.Port <= 0 || c.Database.Port > 65535 {
		return errors.New("DB_PORT must be between 1 and 65535")
	}
	if strings.TrimSpace(c.Database.User) == "" {
		return errors.New("DB_USER is required")
	}
	if strings.TrimSpace(c.Database.Password) == "" {
		return errors.New("DB_PASSWORD is required")
	}
	if strings.TrimSpace(c.Database.Name) == "" {
		return errors.New("DB_NAME is required")
	}
	if strings.TrimSpace(c.Database.SSLMode) == "" {
		return errors.New("DB_SSL_MODE is required")
	}
	if c.Database.MaxOpenConns <= 0 {
		return errors.New("DB_MAX_OPEN_CONNS must be > 0")
	}
	if c.Database.MaxIdleConns < 0 {
		return errors.New("DB_MAX_IDLE_CONNS must be >= 0")
	}
	if c.Database.MaxIdleConns > c.Database.MaxOpenConns {
		return errors.New("DB_MAX_IDLE_CONNS must be <= DB_MAX_OPEN_CONNS")
	}
	if c.Database.ConnMaxLifetime <= 0 {
		return errors.New("DB_CONN_MAX_LIFETIME_MIN must be > 0")
	}

	if strings.TrimSpace(c.Redis.Host) == "" {
		return errors.New("REDIS_HOST is required")
	}
	if c.Redis.Port <= 0 || c.Redis.Port > 65535 {
		return errors.New("REDIS_PORT must be between 1 and 65535")
	}
	if c.Redis.DB < 0 {
		return errors.New("REDIS_DB must be >= 0")
	}
	if c.Redis.DialTimeout <= 0 {
		return errors.New("REDIS_DIAL_TIMEOUT_SEC must be > 0")
	}
	if c.Redis.ReadTimeout <= 0 {
		return errors.New("REDIS_READ_TIMEOUT_SEC must be > 0")
	}
	if c.Redis.PoolSize <= 0 {
		return errors.New("REDIS_POOL_SIZE must be > 0")
	}

	if strings.TrimSpace(c.LLM.Provider) == "" {
		return errors.New("LLM_PROVIDER is required")
	}
	if strings.TrimSpace(c.LLM.Model) == "" {
		return errors.New("LLM_MODEL is required")
	}
	if c.LLM.Temperature < 0 || c.LLM.Temperature > 2 {
		return errors.New("LLM_TEMPERATURE must be between 0 and 2")
	}
	if c.LLM.MaxTokens <= 0 {
		return errors.New("LLM_MAX_TOKENS must be > 0")
	}
	if c.LLM.Timeout <= 0 {
		return errors.New("LLM_TIMEOUT_SEC must be > 0")
	}

	provider := strings.ToLower(strings.TrimSpace(c.LLM.Provider))
	if provider != "mock" && strings.TrimSpace(c.LLM.APIKey) == "" {
		return errors.New("LLM_API_KEY is required when LLM_PROVIDER is not mock")
	}

	if strings.TrimSpace(c.LLM.EmbeddingBaseURL) == "" {
		return errors.New("LLM_EMBEDDING_BASE_URL is required")
	}

	if strings.TrimSpace(c.LLM.EmbeddingModel) == "" {
		return errors.New("LLM_EMBEDDING_MODEL is required")
	}

	if strings.TrimSpace(c.LLM.EmbeddingAPIKey) == "" {
		c.LLM.EmbeddingAPIKey = c.LLM.APIKey
	}

	if strings.TrimSpace(c.JWT.Secret) == "" {
		return errors.New("JWT_SECRET is required")
	}
	if len(c.JWT.Secret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters")
	}
	if c.JWT.AccessTTL <= 0 {
		return errors.New("JWT_ACCESS_TTL_MIN must be > 0")
	}
	if c.JWT.RefreshTTL <= 0 {
		return errors.New("JWT_REFRESH_TTL_DAY must be > 0")
	}

	return nil
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		d.Host,
		d.Port,
		d.User,
		d.Password,
		d.Name,
		d.SSLMode,
	)
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

func (a AppConfig) ListenAddress() string {
	return fmt.Sprintf("%s:%d", a.Host, a.Port)
}

func getEnv(key string, defaultValue string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvInt(key string, defaultValue int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be integer: %w", key, err)
	}

	return parsed, nil
}

func getEnvFloat64(key string, defaultValue float64) (float64, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be float: %w", key, err)
	}

	return parsed, nil
}

func getEnvBool(key string, defaultValue bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be boolean: %w", key, err)
	}

	return parsed, nil
}
