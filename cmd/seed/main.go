package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/herupras/ai-chat-bot/backend/internal/bootstrap"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/database"
)

func main() {
	ctx := context.Background()

	dryRun := flag.Bool("dry-run", false, "execute seed without persisting data")
	rollback := flag.Bool("rollback", false, "rollback bootstrap data")
	flag.Parse()

	dbCfg, err := loadDatabaseConfig()
	if err != nil {
		log.Fatalf("failed to load database config: %v", err)
	}

	db, err := database.NewPostgres(dbCfg)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to access sql db: %v", err)
	}
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			log.Printf("failed to close sql db: %v", closeErr)
		}
	}()

	opts := bootstrap.DefaultOptions()
	opts.TenantCode = getEnv("BOOTSTRAP_TENANT_CODE", opts.TenantCode)
	opts.TenantName = getEnv("BOOTSTRAP_TENANT_NAME", opts.TenantName)
	opts.DomainKey = getEnv("BOOTSTRAP_DOMAIN_KEY", opts.DomainKey)
	opts.DomainName = getEnv("BOOTSTRAP_DOMAIN_NAME", opts.DomainName)
	opts.UserExternalID = getEnv("BOOTSTRAP_USER_EXTERNAL_ID", opts.UserExternalID)
	opts.UserName = getEnv("BOOTSTRAP_USER_NAME", opts.UserName)
	opts.AdminEmail = getEnv("BOOTSTRAP_ADMIN_EMAIL", opts.AdminEmail)
	opts.AdminName = getEnv("BOOTSTRAP_ADMIN_NAME", opts.AdminName)
	opts.AdminPasswordHash = strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_PASSWORD_HASH"))
	opts.DryRun = *dryRun

	seeder := bootstrap.NewSeeder(db)
	if *rollback {
		if err := seeder.Rollback(ctx, opts); err != nil {
			log.Fatalf("bootstrap rollback failed: %v", err)
		}
		if opts.DryRun {
			log.Printf("bootstrap rollback dry run completed for tenant=%s domain=%s", opts.TenantCode, opts.DomainKey)
			return
		}
		log.Printf("bootstrap rollback completed for tenant=%s domain=%s", opts.TenantCode, opts.DomainKey)
		return
	}

	if err := seeder.Run(ctx, opts); err != nil {
		log.Fatalf("bootstrap seed failed: %v", err)
	}

	if opts.DryRun {
		log.Printf("bootstrap dry run completed for tenant=%s domain=%s admin=%s", opts.TenantCode, opts.DomainKey, opts.AdminEmail)
		return
	}

	log.Printf("bootstrap seed completed for tenant=%s domain=%s admin=%s", opts.TenantCode, opts.DomainKey, opts.AdminEmail)
}

func loadDatabaseConfig() (config.DatabaseConfig, error) {
	dbPort, err := getEnvInt("DB_PORT", 5432)
	if err != nil {
		return config.DatabaseConfig{}, err
	}

	dbMaxOpenConns, err := getEnvInt("DB_MAX_OPEN_CONNS", 25)
	if err != nil {
		return config.DatabaseConfig{}, err
	}

	dbMaxIdleConns, err := getEnvInt("DB_MAX_IDLE_CONNS", 10)
	if err != nil {
		return config.DatabaseConfig{}, err
	}

	dbConnMaxLifetimeMin, err := getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 30)
	if err != nil {
		return config.DatabaseConfig{}, err
	}

	cfg := config.DatabaseConfig{
		Host:            getEnv("DB_HOST", "localhost"),
		Port:            dbPort,
		User:            getEnv("DB_USER", "postgres"),
		Password:        getEnv("DB_PASSWORD", "postgres"),
		Name:            getEnv("DB_NAME", "ai_chat_bot"),
		SSLMode:         getEnv("DB_SSL_MODE", "disable"),
		MaxOpenConns:    dbMaxOpenConns,
		MaxIdleConns:    dbMaxIdleConns,
		ConnMaxLifetime: time.Duration(dbConnMaxLifetimeMin) * time.Minute,
	}

	if strings.TrimSpace(cfg.Host) == "" {
		return config.DatabaseConfig{}, errors.New("DB_HOST is required")
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		return config.DatabaseConfig{}, errors.New("DB_PORT must be between 1 and 65535")
	}
	if strings.TrimSpace(cfg.User) == "" {
		return config.DatabaseConfig{}, errors.New("DB_USER is required")
	}
	if strings.TrimSpace(cfg.Password) == "" {
		return config.DatabaseConfig{}, errors.New("DB_PASSWORD is required")
	}
	if strings.TrimSpace(cfg.Name) == "" {
		return config.DatabaseConfig{}, errors.New("DB_NAME is required")
	}
	if strings.TrimSpace(cfg.SSLMode) == "" {
		return config.DatabaseConfig{}, errors.New("DB_SSL_MODE is required")
	}
	if cfg.MaxOpenConns <= 0 {
		return config.DatabaseConfig{}, errors.New("DB_MAX_OPEN_CONNS must be > 0")
	}
	if cfg.MaxIdleConns < 0 || cfg.MaxIdleConns > cfg.MaxOpenConns {
		return config.DatabaseConfig{}, errors.New("DB_MAX_IDLE_CONNS must be >= 0 and <= DB_MAX_OPEN_CONNS")
	}
	if cfg.ConnMaxLifetime <= 0 {
		return config.DatabaseConfig{}, errors.New("DB_CONN_MAX_LIFETIME_MIN must be > 0")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be integer: %w", key, err)
	}
	return parsed, nil
}
