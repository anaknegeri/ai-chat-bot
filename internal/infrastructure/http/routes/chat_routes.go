package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http/handler"
)

func RegisterChatRoutes(app *fiber.App, chatHandler *handler.ChatHandler) {
	chatGroup := app.Group("/api/v1/chat")
	chatGroup.Post("/sessions", chatHandler.CreateSession)
	chatGroup.Post("/sessions/:sessionID/messages", chatHandler.SendMessage)
	chatGroup.Post("/sessions/:sessionID/stream", chatHandler.StreamMessage)
	chatGroup.Get("/sessions/:sessionID/messages", chatHandler.GetHistory)
}
