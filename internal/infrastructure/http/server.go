package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http/handler"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http/routes"
)

func NewHTTPServer(cfg config.AppConfig, chatHandler *handler.ChatHandler, authHandler *handler.AuthHandler) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      cfg.Name,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"env":    cfg.Env,
		})
	})

	if authHandler != nil {
		routes.RegisterAuthRoutes(app, authHandler)
	}
	routes.RegisterChatRoutes(app, chatHandler)

	return app
}
