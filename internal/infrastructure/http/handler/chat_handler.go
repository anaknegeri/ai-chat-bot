package handler

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	appservices "github.com/herupras/ai-chat-bot/backend/internal/application/services"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
	"github.com/herupras/ai-chat-bot/backend/pkg/response"
	"gorm.io/datatypes"
)

type ChatHandler struct {
	chatService appservices.ChatService
}

func NewChatHandler(chatService appservices.ChatService) *ChatHandler {
	return &ChatHandler{chatService: chatService}
}

type createSessionRequest struct {
	TenantID         string         `json:"tenant_id"`
	DomainConfigID   *string        `json:"domain_config_id,omitempty"`
	UserID           string         `json:"user_id"`
	Channel          string         `json:"channel"`
	ChannelSessionID *string        `json:"channel_session_id,omitempty"`
	Metadata         datatypes.JSON `json:"metadata,omitempty"`
}

type sendMessageRequest struct {
	TenantID    string         `json:"tenant_id"`
	MessageText string         `json:"message_text"`
	ContentJSON datatypes.JSON `json:"content_json,omitempty"`
}

func (h *ChatHandler) CreateSession(c *fiber.Ctx) error {
	var req createSessionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid_body", "invalid request body")
	}

	tenantID, err := parseUUID(req.TenantID)
	if err != nil {
		return response.BadRequest(c, "invalid_tenant_id", "invalid tenant_id")
	}

	userID, err := parseUUID(req.UserID)
	if err != nil {
		return response.BadRequest(c, "invalid_user_id", "invalid user_id")
	}

	var domainConfigID *uuid.UUID
	if req.DomainConfigID != nil {
		parsedDomainConfigID, err := parseUUID(*req.DomainConfigID)
		if err != nil {
			return response.BadRequest(c, "invalid_domain_config_id", "invalid domain_config_id")
		}
		domainConfigID = &parsedDomainConfigID
	}

	session, err := h.chatService.CreateSession(c.UserContext(), appdto.CreateChatSessionRequest{
		TenantID:         tenantID,
		DomainConfigID:   domainConfigID,
		UserID:           userID,
		Channel:          entities.ChatChannel(req.Channel),
		ChannelSessionID: req.ChannelSessionID,
		Metadata:         req.Metadata,
	})
	if err != nil {
		if errors.Is(err, appservices.ErrInvalidChatRequest) {
			return response.BadRequest(c, "invalid_request", err.Error())
		}
		return response.InternalError(c, "create_session_failed", "failed to create chat session")
	}

	return response.Created(c, "session created", session)
}

func (h *ChatHandler) SendMessage(c *fiber.Ctx) error {
	sessionID, err := parseUUID(c.Params("sessionID"))
	if err != nil {
		return response.BadRequest(c, "invalid_session_id", "invalid sessionID")
	}

	var req sendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid_body", "invalid request body")
	}

	tenantID, err := parseUUID(req.TenantID)
	if err != nil {
		return response.BadRequest(c, "invalid_tenant_id", "invalid tenant_id")
	}

	message, err := h.chatService.SendMessage(c.UserContext(), appdto.SendChatMessageRequest{
		TenantID:    tenantID,
		SessionID:   sessionID,
		MessageText: req.MessageText,
		ContentJSON: req.ContentJSON,
	})
	if err != nil {
		switch {
		case errors.Is(err, appservices.ErrInvalidChatRequest), errors.Is(err, appservices.ErrMessageTextEmpty):
			return response.BadRequest(c, "invalid_request", err.Error())
		case errors.Is(err, domainrepos.ErrChatSessionNotFound):
			return response.NotFound(c, "session_not_found", "chat session not found")
		default:
			return response.InternalError(c, "send_message_failed", "failed to send message")
		}
	}

	return response.Created(c, "message sent", message)
}

func (h *ChatHandler) StreamMessage(c *fiber.Ctx) error {
	sessionID, err := parseUUID(c.Params("sessionID"))
	if err != nil {
		return response.BadRequest(c, "invalid_session_id", "invalid sessionID")
	}

	var req sendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid_body", "invalid request body")
	}

	tenantID, err := parseUUID(req.TenantID)
	if err != nil {
		return response.BadRequest(c, "invalid_tenant_id", "invalid tenant_id")
	}

	ctx := c.UserContext()
	streamStart := time.Now()
	streamResult, err := h.chatService.StreamMessage(ctx, appdto.SendChatMessageRequest{
		TenantID:    tenantID,
		SessionID:   sessionID,
		MessageText: req.MessageText,
		ContentJSON: req.ContentJSON,
	})
	if err != nil {
		switch {
		case errors.Is(err, appservices.ErrInvalidChatRequest), errors.Is(err, appservices.ErrMessageTextEmpty):
			return response.BadRequest(c, "invalid_request", err.Error())
		case errors.Is(err, domainrepos.ErrChatSessionNotFound):
			return response.NotFound(c, "session_not_found", "chat session not found")
		default:
			return response.InternalError(c, "stream_message_failed", "failed to stream message")
		}
	}

	c.Set(fiber.HeaderContentType, "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")
	c.Status(fiber.StatusOK)

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		defer streamResult.Stream.Close()
		chunks := make([]*schema.Message, 0, 16)

		for {
			chunk, recvErr := streamResult.Stream.Recv()
			if recvErr != nil {
				if errors.Is(recvErr, io.EOF) {
					break
				}

				log.Printf("chat_handler: stream_recv_failed tenant_id=%s session_id=%s error=%v", tenantID, sessionID, recvErr)
				_, _ = fmt.Fprintf(w, "event: error\\ndata: %s\\n\\n", `{"message":"stream failed"}`)
				_ = w.Flush()
				return
			}

			if chunk == nil || strings.TrimSpace(chunk.Content) == "" {
				continue
			}

			chunks = append(chunks, chunk)
			_, _ = fmt.Fprintf(w, "event: token\\ndata: %s\\n\\n", encodeSSEData(chunk.Content))
			if flushErr := w.Flush(); flushErr != nil {
				return
			}
		}

		finalText := ""
		var tokenInput *int
		var tokenOutput *int
		var requestID *string
		var traceID *string
		if len(chunks) > 0 {
			if merged, mergeErr := schema.ConcatMessages(chunks); mergeErr == nil {
				finalText = strings.TrimSpace(merged.Content)
				if merged.ResponseMeta != nil && merged.ResponseMeta.Usage != nil {
					promptTokens := merged.ResponseMeta.Usage.PromptTokens
					completionTokens := merged.ResponseMeta.Usage.CompletionTokens
					tokenInput = &promptTokens
					tokenOutput = &completionTokens
				}
				requestID = extractExtraString(merged.Extra, "request_id", "requestId")
				traceID = extractExtraString(merged.Extra, "trace_id", "traceId")
			}
		}

		if finalText != "" {
			_, finalizeErr := h.chatService.FinalizeStreamMessage(ctx, appdto.FinalizeStreamMessageRequest{
				TenantID:    tenantID,
				SessionID:   sessionID,
				MessageText: finalText,
				TokenInput:  tokenInput,
				TokenOutput: tokenOutput,
				RequestID:   requestID,
				TraceID:     traceID,
			})
			if finalizeErr != nil {
				log.Printf("chat_handler: stream_finalize_failed tenant_id=%s session_id=%s error=%v", tenantID, sessionID, finalizeErr)
				_, _ = fmt.Fprintf(w, "event: error\\ndata: %s\\n\\n", `{"message":"failed to persist streamed response"}`)
			}
		}

		_, _ = fmt.Fprintf(w, "event: done\\ndata: %s\\n\\n", encodeSSEData(finalText))
		_ = w.Flush()
		log.Printf("chat_handler: stream_completed tenant_id=%s session_id=%s duration_ms=%d", tenantID, sessionID, time.Since(streamStart).Milliseconds())
	})

	return nil
}

func (h *ChatHandler) GetHistory(c *fiber.Ctx) error {
	sessionID, err := parseUUID(c.Params("sessionID"))
	if err != nil {
		return response.BadRequest(c, "invalid_session_id", "invalid sessionID")
	}

	tenantID, err := parseUUID(c.Query("tenant_id"))
	if err != nil {
		return response.BadRequest(c, "invalid_tenant_id", "invalid tenant_id")
	}

	limit := c.QueryInt("limit", 50)
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	offset := c.QueryInt("offset", 0)
	if offset < 0 {
		offset = 0
	}

	messages, err := h.chatService.GetHistory(c.UserContext(), appdto.GetChatHistoryRequest{
		TenantID:  tenantID,
		SessionID: sessionID,
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		switch {
		case errors.Is(err, appservices.ErrInvalidChatRequest):
			return response.BadRequest(c, "invalid_request", err.Error())
		case errors.Is(err, domainrepos.ErrChatSessionNotFound):
			return response.NotFound(c, "session_not_found", "chat session not found")
		default:
			return response.InternalError(c, "get_history_failed", "failed to get message history")
		}
	}

	return response.Success(c, "history retrieved", messages)
}

func extractExtraString(extra map[string]any, keys ...string) *string {
	for _, key := range keys {
		value, ok := extra[key]
		if !ok {
			continue
		}

		str, ok := value.(string)
		if !ok {
			continue
		}

		trimmed := strings.TrimSpace(str)
		if trimmed == "" {
			continue
		}

		return &trimmed
	}

	return nil
}

func encodeSSEData(value string) string {
	escaped := strings.ReplaceAll(value, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, `"`, `\\"`)
	escaped = strings.ReplaceAll(escaped, "\n", "\\n")
	escaped = strings.ReplaceAll(escaped, "\r", "")
	return `"` + escaped + `"`
}

func parseUUID(value string) (uuid.UUID, error) {
	return uuid.Parse(strings.TrimSpace(value))
}
