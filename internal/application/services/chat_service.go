package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
	domainservices "github.com/herupras/ai-chat-bot/backend/internal/domain/services"
	"gorm.io/datatypes"
)

var (
	ErrInvalidChatRequest = errors.New("invalid chat request")
	ErrMessageTextEmpty   = errors.New("message_text is required")
	ErrAIResponseEmpty    = errors.New("ai response is empty")
)

const defaultAIFallbackMessage = "Maaf, layanan AI sedang gangguan. Coba beberapa saat lagi."

type ChatService interface {
	CreateSession(ctx context.Context, req appdto.CreateChatSessionRequest) (*entities.ChatSession, error)
	SendMessage(ctx context.Context, req appdto.SendChatMessageRequest) (*entities.ChatMessage, error)
	StreamMessage(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error)
	FinalizeStreamMessage(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error)
	GetHistory(ctx context.Context, req appdto.GetChatHistoryRequest) ([]entities.ChatMessage, error)
}

type chatService struct {
	sessionRepo domainrepos.ChatSessionRepository
	messageRepo domainrepos.ChatMessageRepository
	aiService   domainservices.AIService
}

func NewChatService(
	sessionRepo domainrepos.ChatSessionRepository,
	messageRepo domainrepos.ChatMessageRepository,
	aiService domainservices.AIService,
) ChatService {
	return &chatService{
		sessionRepo: sessionRepo,
		messageRepo: messageRepo,
		aiService:   aiService,
	}
}

func (s *chatService) CreateSession(ctx context.Context, req appdto.CreateChatSessionRequest) (*entities.ChatSession, error) {
	if req.TenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: tenant_id is required", ErrInvalidChatRequest)
	}
	if req.UserID == uuid.Nil {
		return nil, fmt.Errorf("%w: user_id is required", ErrInvalidChatRequest)
	}
	if !isValidChatChannel(req.Channel) {
		return nil, fmt.Errorf("%w: channel is invalid", ErrInvalidChatRequest)
	}

	now := time.Now().UTC()
	session := &entities.ChatSession{
		TenantID:         req.TenantID,
		DomainConfigID:   req.DomainConfigID,
		UserID:           req.UserID,
		Channel:          req.Channel,
		ChannelSessionID: req.ChannelSessionID,
		Status:           entities.ChatSessionStatusActive,
		ContextSummary:   datatypes.JSON([]byte(`{}`)),
		Metadata:         normalizeJSON(req.Metadata),
		StartedAt:        now,
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	return session, nil
}

func (s *chatService) SendMessage(ctx context.Context, req appdto.SendChatMessageRequest) (*entities.ChatMessage, error) {
	messageText, err := validateSendMessageRequest(req)
	if err != nil {
		return nil, err
	}

	if _, err := s.sessionRepo.GetByID(ctx, req.TenantID, req.SessionID); err != nil {
		return nil, err
	}

	if _, err := s.createInboundUserMessage(ctx, req, messageText); err != nil {
		return nil, err
	}

	conversation, err := s.buildConversationMessages(ctx, req.TenantID, req.SessionID)
	if err != nil {
		return nil, err
	}

	aiStart := time.Now()
	aiReply, err := s.aiService.GenerateReply(ctx, conversation)
	aiLatencyMs := time.Since(aiStart).Milliseconds()
	if err != nil {
		if isTimeoutError(err) {
			log.Printf("chat_service: ai_generate_timeout tenant_id=%s session_id=%s latency_ms=%d error=%v", req.TenantID, req.SessionID, aiLatencyMs, err)
		} else {
			log.Printf("chat_service: ai_generate_failed tenant_id=%s session_id=%s latency_ms=%d error=%v", req.TenantID, req.SessionID, aiLatencyMs, err)
		}
		return s.persistAssistantMessage(ctx, req.TenantID, req.SessionID, defaultAIFallbackMessage, nil, nil, nil, nil)
	}

	assistantText := strings.TrimSpace(aiReply.Content)
	if assistantText == "" {
		log.Printf("chat_service: ai_empty_response tenant_id=%s session_id=%s latency_ms=%d", req.TenantID, req.SessionID, aiLatencyMs)
		assistantText = defaultAIFallbackMessage
	}

	tokenInput, tokenOutput := extractTokenUsage(aiReply)
	requestID := extractExtraString(aiReply.Extra, "request_id", "requestId")
	traceID := extractExtraString(aiReply.Extra, "trace_id", "traceId")

	log.Printf("chat_service: ai_generate_success tenant_id=%s session_id=%s latency_ms=%d", req.TenantID, req.SessionID, aiLatencyMs)
	return s.persistAssistantMessage(ctx, req.TenantID, req.SessionID, assistantText, tokenInput, tokenOutput, requestID, traceID)
}

func (s *chatService) StreamMessage(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error) {
	messageText, err := validateSendMessageRequest(req)
	if err != nil {
		return nil, err
	}

	if _, err := s.sessionRepo.GetByID(ctx, req.TenantID, req.SessionID); err != nil {
		return nil, err
	}

	if _, err := s.createInboundUserMessage(ctx, req, messageText); err != nil {
		return nil, err
	}

	conversation, err := s.buildConversationMessages(ctx, req.TenantID, req.SessionID)
	if err != nil {
		return nil, err
	}

	aiStart := time.Now()
	stream, err := s.aiService.StreamReply(ctx, conversation)
	aiLatencyMs := time.Since(aiStart).Milliseconds()
	if err != nil {
		if isTimeoutError(err) {
			log.Printf("chat_service: ai_stream_start_timeout tenant_id=%s session_id=%s latency_ms=%d error=%v", req.TenantID, req.SessionID, aiLatencyMs, err)
		} else {
			log.Printf("chat_service: ai_stream_start_failed tenant_id=%s session_id=%s latency_ms=%d error=%v", req.TenantID, req.SessionID, aiLatencyMs, err)
		}
		fallback := schema.AssistantMessage(defaultAIFallbackMessage, nil)
		return &appdto.StreamChatMessageResult{Stream: schema.StreamReaderFromArray([]*schema.Message{fallback})}, nil
	}

	log.Printf("chat_service: ai_stream_started tenant_id=%s session_id=%s latency_ms=%d", req.TenantID, req.SessionID, aiLatencyMs)
	return &appdto.StreamChatMessageResult{Stream: stream}, nil
}

func (s *chatService) FinalizeStreamMessage(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error) {
	if req.TenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: tenant_id is required", ErrInvalidChatRequest)
	}
	if req.SessionID == uuid.Nil {
		return nil, fmt.Errorf("%w: session_id is required", ErrInvalidChatRequest)
	}

	assistantText := strings.TrimSpace(req.MessageText)
	if assistantText == "" {
		return nil, ErrAIResponseEmpty
	}

	if _, err := s.sessionRepo.GetByID(ctx, req.TenantID, req.SessionID); err != nil {
		return nil, err
	}

	return s.persistAssistantMessage(ctx, req.TenantID, req.SessionID, assistantText, req.TokenInput, req.TokenOutput, req.RequestID, req.TraceID)
}

func (s *chatService) GetHistory(ctx context.Context, req appdto.GetChatHistoryRequest) ([]entities.ChatMessage, error) {
	if req.TenantID == uuid.Nil {
		return nil, fmt.Errorf("%w: tenant_id is required", ErrInvalidChatRequest)
	}
	if req.SessionID == uuid.Nil {
		return nil, fmt.Errorf("%w: session_id is required", ErrInvalidChatRequest)
	}

	if req.Limit < 0 || req.Offset < 0 {
		return nil, fmt.Errorf("%w: limit and offset must be non-negative", ErrInvalidChatRequest)
	}

	if _, err := s.sessionRepo.GetByID(ctx, req.TenantID, req.SessionID); err != nil {
		return nil, err
	}

	messages, err := s.messageRepo.ListBySessionID(ctx, req.TenantID, req.SessionID, req.Limit, req.Offset)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (s *chatService) persistAssistantMessage(
	ctx context.Context,
	tenantID uuid.UUID,
	sessionID uuid.UUID,
	assistantText string,
	tokenInput *int,
	tokenOutput *int,
	requestID *string,
	traceID *string,
) (*entities.ChatMessage, error) {
	assistantMessage := &entities.ChatMessage{
		TenantID:    tenantID,
		SessionID:   sessionID,
		Direction:   entities.ChatMessageDirectionOutbound,
		Role:        entities.ChatMessageRoleAssistant,
		MessageText: &assistantText,
		ContentJSON: datatypes.JSON([]byte(`{}`)),
		TokenInput:  tokenInput,
		TokenOutput: tokenOutput,
		RequestID:   requestID,
		TraceID:     traceID,
	}

	modelName := strings.TrimSpace(s.aiService.ModelName())
	if modelName != "" {
		assistantMessage.ModelName = &modelName
	}

	if err := s.messageRepo.Create(ctx, assistantMessage); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if err := s.sessionRepo.UpdateLastMessageAt(ctx, tenantID, sessionID, now); err != nil {
		return nil, err
	}

	return assistantMessage, nil
}

func extractTokenUsage(message *schema.Message) (*int, *int) {
	if message == nil || message.ResponseMeta == nil || message.ResponseMeta.Usage == nil {
		return nil, nil
	}

	usage := message.ResponseMeta.Usage
	promptTokens := usage.PromptTokens
	completionTokens := usage.CompletionTokens
	return &promptTokens, &completionTokens
}

func isTimeoutError(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	return strings.Contains(strings.ToLower(err.Error()), "timeout")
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

func validateSendMessageRequest(req appdto.SendChatMessageRequest) (string, error) {
	if req.TenantID == uuid.Nil {
		return "", fmt.Errorf("%w: tenant_id is required", ErrInvalidChatRequest)
	}
	if req.SessionID == uuid.Nil {
		return "", fmt.Errorf("%w: session_id is required", ErrInvalidChatRequest)
	}

	messageText := strings.TrimSpace(req.MessageText)
	if messageText == "" {
		return "", ErrMessageTextEmpty
	}

	return messageText, nil
}

func (s *chatService) createInboundUserMessage(ctx context.Context, req appdto.SendChatMessageRequest, messageText string) (*entities.ChatMessage, error) {
	message := &entities.ChatMessage{
		TenantID:    req.TenantID,
		SessionID:   req.SessionID,
		Direction:   entities.ChatMessageDirectionInbound,
		Role:        entities.ChatMessageRoleUser,
		MessageText: &messageText,
		ContentJSON: normalizeJSON(req.ContentJSON),
	}

	if err := s.messageRepo.Create(ctx, message); err != nil {
		return nil, err
	}

	return message, nil
}

func (s *chatService) buildConversationMessages(ctx context.Context, tenantID, sessionID uuid.UUID) ([]*schema.Message, error) {
	messages, err := s.messageRepo.ListBySessionID(ctx, tenantID, sessionID, 50, 0)
	if err != nil {
		return nil, err
	}

	conversation := make([]*schema.Message, 0, len(messages))
	for i := range messages {
		msg := messages[i]
		if msg.MessageText == nil {
			continue
		}

		content := strings.TrimSpace(*msg.MessageText)
		if content == "" {
			continue
		}

		role := schema.User
		if msg.Role == entities.ChatMessageRoleAssistant {
			role = schema.Assistant
		}
		if msg.Role == entities.ChatMessageRoleSystem {
			role = schema.System
		}

		conversation = append(conversation, &schema.Message{
			Role:    role,
			Content: content,
		})
	}

	if len(conversation) == 0 {
		return nil, ErrMessageTextEmpty
	}

	return conversation, nil
}

func isValidChatChannel(channel entities.ChatChannel) bool {
	switch channel {
	case entities.ChatChannelWhatsApp,
		entities.ChatChannelTelegram,
		entities.ChatChannelWebchat,
		entities.ChatChannelAPI:
		return true
	default:
		return false
	}
}

func normalizeJSON(value datatypes.JSON) datatypes.JSON {
	if len(value) == 0 {
		return datatypes.JSON([]byte(`{}`))
	}

	return value
}
