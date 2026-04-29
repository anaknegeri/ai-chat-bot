package handler

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	appservices "github.com/herupras/ai-chat-bot/backend/internal/application/services"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
	"github.com/herupras/ai-chat-bot/backend/pkg/response"
)

type AuthHandler struct {
	authService appservices.AuthService
}

func NewAuthHandler(authService appservices.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req appdto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid_body", "invalid request body")
	}

	tenantIDStr := c.Get("X-Tenant-ID")
	if tenantIDStr == "" {
		return response.BadRequest(c, "missing_tenant_id", "X-Tenant-ID header is required")
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return response.BadRequest(c, "invalid_tenant_id", "invalid tenant ID")
	}

	resp, err := h.authService.Login(c.UserContext(), tenantID, req)
	if err != nil {
		if errors.Is(err, domainrepos.ErrInvalidCredentials) || errors.Is(err, domainrepos.ErrAuthUserInactive) {
			return response.Unauthorized(c, "invalid_credentials", err.Error())
		}
		return response.InternalError(c, "login_failed", "login failed")
	}

	return response.Success(c, "login successful", resp)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req appdto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid_body", "invalid request body")
	}

	resp, err := h.authService.RefreshToken(c.UserContext(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, domainrepos.ErrInvalidCredentials) || errors.Is(err, domainrepos.ErrAuthUserInactive) {
			return response.Unauthorized(c, "invalid_credentials", err.Error())
		}
		return response.InternalError(c, "refresh_failed", "token refresh failed")
	}

	return response.Success(c, "token refreshed", resp)
}
