package ai

import (
	"context"
	"fmt"
	"strings"

	embeddingcomponent "github.com/cloudwego/eino/components/embedding"
	modelcomponent "github.com/cloudwego/eino/components/model"
	openaiembed "github.com/cloudwego/eino-ext/components/embedding/openai"
	openaichat "github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
)

func NewChatModel(ctx context.Context, cfg config.LLMConfig) (modelcomponent.BaseChatModel, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider != "openai" {
		return nil, fmt.Errorf("unsupported LLM_PROVIDER: %s", cfg.Provider)
	}

	temperature := float32(cfg.Temperature)
	maxCompletionTokens := cfg.MaxTokens

	var extraFields map[string]any
	if cfg.DisableReasoning {
		extraFields = map[string]any{"enable_thinking": false}
	}

	chatModel, err := openaichat.NewChatModel(ctx, &openaichat.ChatModelConfig{
		APIKey:              cfg.APIKey,
		BaseURL:             cfg.BaseURL,
		Model:               cfg.Model,
		Timeout:             cfg.Timeout,
		Temperature:         &temperature,
		MaxCompletionTokens: &maxCompletionTokens,
		ExtraFields:         extraFields,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create chat model: %w", err)
	}

	return chatModel, nil
}

func NewEmbedder(ctx context.Context, cfg config.LLMConfig) (embeddingcomponent.Embedder, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.Provider))
	if provider != "openai" {
		return nil, fmt.Errorf("unsupported LLM_PROVIDER: %s", cfg.Provider)
	}

	apiKey := strings.TrimSpace(cfg.EmbeddingAPIKey)
	if apiKey == "" {
		apiKey = strings.TrimSpace(cfg.APIKey)
	}

	embedder, err := openaiembed.NewEmbedder(ctx, &openaiembed.EmbeddingConfig{
		APIKey:  apiKey,
		BaseURL: cfg.EmbeddingBaseURL,
		Model:   cfg.EmbeddingModel,
		Timeout: cfg.Timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create embedder: %w", err)
	}

	return embedder, nil
}
