//go:build wireinject

package di

import (
	"context"

	"github.com/google/wire"
	"github.com/herupras/ai-chat-bot/backend/internal/app"
	appservices "github.com/herupras/ai-chat-bot/backend/internal/application/services"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/ai"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/cache"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/database"
	httpadapter "github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http"
	handler "github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http/handler"
	infrarRepos "github.com/herupras/ai-chat-bot/backend/internal/infrastructure/repositories"
)

func provideAppConfig(cfg *config.Config) config.AppConfig {
	return cfg.App
}

func provideDatabaseConfig(cfg *config.Config) config.DatabaseConfig {
	return cfg.Database
}

func provideRedisConfig(cfg *config.Config) config.RedisConfig {
	return cfg.Redis
}

func provideJWTConfig(cfg *config.Config) config.JWTConfig {
	return cfg.JWT
}

func provideLLMConfig(cfg *config.Config) config.LLMConfig {
	return cfg.LLM
}

func provideContext() context.Context {
	return context.Background()
}

func InitializeApp() (*app.App, error) {
	wire.Build(
		config.Load,
		provideAppConfig,
		provideDatabaseConfig,
		provideRedisConfig,
		provideJWTConfig,
		provideLLMConfig,
		provideContext,
		database.NewPostgres,
		cache.NewRedis,
		infrarRepos.NewChatSessionRepository,
		infrarRepos.NewChatMessageRepository,
		infrarRepos.NewAuthUserRepository,
		ai.NewChatModel,
		ai.NewEmbedder,
		appservices.NewAIService,
		appservices.NewChatService,
		appservices.NewAuthService,
		handler.NewChatHandler,
		handler.NewAuthHandler,
		httpadapter.NewHTTPServer,
		app.New,
	)

	return &app.App{}, nil
}
