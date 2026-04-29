package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	appdto "github.com/herupras/ai-chat-bot/backend/internal/application/dto"
	appservices "github.com/herupras/ai-chat-bot/backend/internal/application/services"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	"github.com/herupras/ai-chat-bot/backend/internal/domain/entities"
	domainrepos "github.com/herupras/ai-chat-bot/backend/internal/domain/repositories"
	handlerpkg "github.com/herupras/ai-chat-bot/backend/internal/infrastructure/http/handler"
	"gorm.io/datatypes"
)

type mockChatService struct {
	createSessionFn         func(ctx context.Context, req appdto.CreateChatSessionRequest) (*entities.ChatSession, error)
	sendMessageFn           func(ctx context.Context, req appdto.SendChatMessageRequest) (*entities.ChatMessage, error)
	streamMessageFn         func(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error)
	finalizeStreamMessageFn func(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error)
	getHistoryFn            func(ctx context.Context, req appdto.GetChatHistoryRequest) ([]entities.ChatMessage, error)
}

func (m *mockChatService) CreateSession(ctx context.Context, req appdto.CreateChatSessionRequest) (*entities.ChatSession, error) {
	if m.createSessionFn == nil {
		return nil, errors.New("create session not implemented")
	}

	return m.createSessionFn(ctx, req)
}

func (m *mockChatService) SendMessage(ctx context.Context, req appdto.SendChatMessageRequest) (*entities.ChatMessage, error) {
	if m.sendMessageFn == nil {
		return nil, errors.New("send message not implemented")
	}

	return m.sendMessageFn(ctx, req)
}

func (m *mockChatService) StreamMessage(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error) {
	if m.streamMessageFn == nil {
		return nil, errors.New("stream message not implemented")
	}

	return m.streamMessageFn(ctx, req)
}

func (m *mockChatService) FinalizeStreamMessage(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error) {
	if m.finalizeStreamMessageFn == nil {
		return nil, errors.New("finalize stream message not implemented")
	}

	return m.finalizeStreamMessageFn(ctx, req)
}

func (m *mockChatService) GetHistory(ctx context.Context, req appdto.GetChatHistoryRequest) ([]entities.ChatMessage, error) {
	if m.getHistoryFn == nil {
		return nil, errors.New("get history not implemented")
	}

	return m.getHistoryFn(ctx, req)
}

func newTestApp(t *testing.T, svc appservices.ChatService) *fiberAppWrapper {
	t.Helper()

	cfg := config.AppConfig{
		Name:         "ai-chat-bot-test",
		Env:          "test",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}

	app := NewHTTPServer(cfg, handlerpkg.NewChatHandler(svc), nil)
	return &fiberAppWrapper{app: app}
}

type fiberAppWrapper struct {
	app interface {
		Test(req *http.Request, msTimeout ...int) (*http.Response, error)
	}
}

func TestNewHTTPServerHealthEndpoint(t *testing.T) {
	svc := &mockChatService{}
	app := newTestApp(t, svc)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute health request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode health response body: %v", err)
	}

	if body["status"] != "ok" {
		t.Fatalf("expected status field to be ok, got %q", body["status"])
	}

	if body["env"] != "test" {
		t.Fatalf("expected env field to be %q, got %q", "test", body["env"])
	}
}

func TestNewHTTPServerUnknownRoute(t *testing.T) {
	svc := &mockChatService{}
	app := newTestApp(t, svc)

	req := httptest.NewRequest(http.MethodGet, "/unknown-route", nil)
	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute unknown route request: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestNewHTTPServerHealthMethodNotAllowed(t *testing.T) {
	svc := &mockChatService{}
	app := newTestApp(t, svc)

	tests := []struct {
		name       string
		method     string
		statusCode int
	}{
		{
			name:       "post method is not allowed",
			method:     http.MethodPost,
			statusCode: http.StatusMethodNotAllowed,
		},
		{
			name:       "delete method is not allowed",
			method:     http.MethodDelete,
			statusCode: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/health", nil)
			resp, err := app.app.Test(req, -1)
			if err != nil {
				t.Fatalf("failed to execute request: %v", err)
			}

			if resp.StatusCode != tt.statusCode {
				t.Fatalf("expected status %d, got %d", tt.statusCode, resp.StatusCode)
			}
		})
	}
}

func TestCreateSessionEndpoint(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	sessionID := uuid.New()

	svc := &mockChatService{
		createSessionFn: func(ctx context.Context, req appdto.CreateChatSessionRequest) (*entities.ChatSession, error) {
			if req.TenantID != tenantID {
				t.Fatalf("unexpected tenant id")
			}
			if req.UserID != userID {
				t.Fatalf("unexpected user id")
			}

			return &entities.ChatSession{
				BaseModel: entities.BaseModel{ID: sessionID},
				TenantID:  tenantID,
				UserID:    userID,
				Channel:   entities.ChatChannelAPI,
				Status:    entities.ChatSessionStatusActive,
			}, nil
		},
	}

	app := newTestApp(t, svc)

	body := `{"tenant_id":"` + tenantID.String() + `","user_id":"` + userID.String() + `","channel":"api"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute create session request: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
	}
}

func TestSendMessageEndpointSessionNotFound(t *testing.T) {
	tenantID := uuid.New()
	sessionID := uuid.New()

	svc := &mockChatService{
		sendMessageFn: func(ctx context.Context, req appdto.SendChatMessageRequest) (*entities.ChatMessage, error) {
			return nil, domainrepos.ErrChatSessionNotFound
		},
	}

	app := newTestApp(t, svc)

	body := `{"tenant_id":"` + tenantID.String() + `","message_text":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/"+sessionID.String()+"/messages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute send message request: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestGetHistoryEndpoint(t *testing.T) {
	tenantID := uuid.New()
	sessionID := uuid.New()

	svc := &mockChatService{
		getHistoryFn: func(ctx context.Context, req appdto.GetChatHistoryRequest) ([]entities.ChatMessage, error) {
			messageText := "hello"
			return []entities.ChatMessage{
				{
					BaseModelNoUpdatedAt: entities.BaseModelNoUpdatedAt{ID: uuid.New()},
					TenantID:             tenantID,
					SessionID:            sessionID,
					Direction:            entities.ChatMessageDirectionInbound,
					Role:                 entities.ChatMessageRoleUser,
					MessageText:          &messageText,
					ContentJSON:          datatypes.JSON([]byte(`{}`)),
				},
			}, nil
		},
	}

	app := newTestApp(t, svc)

	url := "/api/v1/chat/sessions/" + sessionID.String() + "/messages?tenant_id=" + tenantID.String()
	req := httptest.NewRequest(http.MethodGet, url, nil)

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute get history request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}
}

func TestStreamMessageEndpointSuccess(t *testing.T) {
	tenantID := uuid.New()
	sessionID := uuid.New()

	finalized := false
	svc := &mockChatService{
		streamMessageFn: func(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error) {
			chunks := []*schema.Message{
				{Role: schema.Assistant, Content: "Halo"},
				{
					Role:    schema.Assistant,
					Content: " dunia",
					ResponseMeta: &schema.ResponseMeta{
						Usage: &schema.TokenUsage{
							PromptTokens:     11,
							CompletionTokens: 22,
						},
					},
					Extra: map[string]any{
						"request_id": "req-1",
						"trace_id":   "trace-1",
					},
				},
			}

			return &appdto.StreamChatMessageResult{Stream: schema.StreamReaderFromArray(chunks)}, nil
		},
		finalizeStreamMessageFn: func(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error) {
			finalized = true
			if req.TenantID != tenantID || req.SessionID != sessionID {
				t.Fatalf("unexpected finalize target")
			}
			if req.MessageText != "Halo dunia" {
				t.Fatalf("unexpected merged message: %q", req.MessageText)
			}
			if req.TokenInput == nil || *req.TokenInput != 11 {
				t.Fatalf("unexpected token input: %+v", req.TokenInput)
			}
			if req.TokenOutput == nil || *req.TokenOutput != 22 {
				t.Fatalf("unexpected token output: %+v", req.TokenOutput)
			}
			if req.RequestID == nil || *req.RequestID != "req-1" {
				t.Fatalf("unexpected request_id: %+v", req.RequestID)
			}
			if req.TraceID == nil || *req.TraceID != "trace-1" {
				t.Fatalf("unexpected trace_id: %+v", req.TraceID)
			}

			messageText := req.MessageText
			return &entities.ChatMessage{MessageText: &messageText}, nil
		},
	}

	app := newTestApp(t, svc)

	body := `{"tenant_id":"` + tenantID.String() + `","message_text":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/"+sessionID.String()+"/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute stream message request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	rawBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatalf("failed to read response body: %v", readErr)
	}

	text := string(rawBody)
	if !strings.Contains(text, "event: token") {
		t.Fatalf("expected token event, got body: %s", text)
	}
	if !strings.Contains(text, "event: done") {
		t.Fatalf("expected done event, got body: %s", text)
	}
	if !finalized {
		t.Fatalf("expected finalize to be called")
	}
}

func TestStreamMessageEndpointInvalidInput(t *testing.T) {
	sessionID := uuid.New()

	svc := &mockChatService{}
	app := newTestApp(t, svc)

	body := `{"tenant_id":"not-a-uuid","message_text":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/"+sessionID.String()+"/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute stream request: %v", err)
	}

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
	}
}

func TestStreamMessageEndpointSessionNotFound(t *testing.T) {
	tenantID := uuid.New()
	sessionID := uuid.New()

	svc := &mockChatService{
		streamMessageFn: func(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error) {
			return nil, domainrepos.ErrChatSessionNotFound
		},
	}

	app := newTestApp(t, svc)

	body := `{"tenant_id":"` + tenantID.String() + `","message_text":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/"+sessionID.String()+"/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute stream request: %v", err)
	}

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, resp.StatusCode)
	}
}

func TestStreamMessageEndpointStreamError(t *testing.T) {
	tenantID := uuid.New()
	sessionID := uuid.New()
	finalized := false

	svc := &mockChatService{
		streamMessageFn: func(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error) {
			source := schema.StreamReaderFromArray([]int{1})
			streamWithError := schema.StreamReaderWithConvert(source, func(_ int) (*schema.Message, error) {
				return nil, errors.New("upstream stream error")
			})
			return &appdto.StreamChatMessageResult{Stream: streamWithError}, nil
		},
		finalizeStreamMessageFn: func(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error) {
			finalized = true
			return nil, nil
		},
	}

	app := newTestApp(t, svc)

	body := `{"tenant_id":"` + tenantID.String() + `","message_text":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/"+sessionID.String()+"/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute stream request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	rawBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatalf("failed to read response body: %v", readErr)
	}

	if !strings.Contains(string(rawBody), "event: error") {
		t.Fatalf("expected stream error event, got body: %s", string(rawBody))
	}
	if finalized {
		t.Fatalf("did not expect finalize to be called on stream error")
	}
}

func TestStreamMessageEndpointEOFWithoutChunks(t *testing.T) {
	tenantID := uuid.New()
	sessionID := uuid.New()
	finalized := false

	svc := &mockChatService{
		streamMessageFn: func(ctx context.Context, req appdto.SendChatMessageRequest) (*appdto.StreamChatMessageResult, error) {
			empty := make([]*schema.Message, 0)
			return &appdto.StreamChatMessageResult{Stream: schema.StreamReaderFromArray(empty)}, nil
		},
		finalizeStreamMessageFn: func(ctx context.Context, req appdto.FinalizeStreamMessageRequest) (*entities.ChatMessage, error) {
			finalized = true
			return nil, nil
		},
	}

	app := newTestApp(t, svc)

	body := `{"tenant_id":"` + tenantID.String() + `","message_text":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/chat/sessions/"+sessionID.String()+"/stream", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.app.Test(req, -1)
	if err != nil {
		t.Fatalf("failed to execute stream request: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	rawBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatalf("failed to read response body: %v", readErr)
	}

	if !strings.Contains(string(rawBody), "event: done") {
		t.Fatalf("expected done event, got body: %s", string(rawBody))
	}
	if finalized {
		t.Fatalf("did not expect finalize to be called for empty stream")
	}
}
