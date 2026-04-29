package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type App struct {
	Config *config.Config
	HTTP   *fiber.App
	DB     *gorm.DB
	Redis  *redis.Client
}

func New(cfg *config.Config, httpApp *fiber.App, db *gorm.DB, redisClient *redis.Client) *App {
	return &App{
		Config: cfg,
		HTTP:   httpApp,
		DB:     db,
		Redis:  redisClient,
	}
}

func (a *App) ListenAddress() string {
	return a.Config.App.ListenAddress()
}

func (a *App) Shutdown(ctx context.Context) error {
	var errs []error

	if err := a.HTTP.ShutdownWithContext(ctx); err != nil {
		errs = append(errs, fmt.Errorf("failed to shutdown http server: %w", err))
	}

	if err := a.Redis.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close redis connection: %w", err))
	}

	sqlDB, err := a.DB.DB()
	if err != nil {
		errs = append(errs, fmt.Errorf("failed to get sql db from gorm: %w", err))
	} else if err := sqlDB.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close postgres connection: %w", err))
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	return nil
}
