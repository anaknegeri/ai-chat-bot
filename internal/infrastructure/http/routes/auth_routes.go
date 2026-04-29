package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http/handler"
)

func RegisterAuthRoutes(app *fiber.App, authHandler *handler.AuthHandler) {
	auth := app.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/refresh", authHandler.Refresh)
}
