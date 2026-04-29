package services

import (
	"context"
	"errors"
	"fmt"

	embeddingcomponent "github.com/cloudwego/eino/components/embedding"
	modelcomponent "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/herupras/ai-chat-bot/backend/internal/config"
	domainservices "github.com/herupras/ai-chat-bot/backend/internal/domain/services"
)

type aiService struct {
	chatModel modelcomponent.BaseChatModel
	embedder  embeddingcomponent.Embedder
	modelName string
}

func NewAIService(
	chatModel modelcomponent.BaseChatModel,
	embedder embeddingcomponent.Embedder,
	llmCfg config.LLMConfig,
) domainservices.AIService {
	return &aiService{
		chatModel: chatModel,
		embedder:  embedder,
		modelName: llmCfg.Model,
	}
}

func (s *aiService) GenerateReply(ctx context.Context, messages []*schema.Message) (*schema.Message, error) {
	if len(messages) == 0 {
		return nil, errors.New("messages are required")
	}

	msg, err := s.chatModel.Generate(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to generate AI reply: %w", err)
	}

	return msg, nil
}

func (s *aiService) StreamReply(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error) {
	if len(messages) == 0 {
		return nil, errors.New("messages are required")
	}

	stream, err := s.chatModel.Stream(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to stream AI reply: %w", err)
	}

	return stream, nil
}

func (s *aiService) EmbedStrings(ctx context.Context, texts []string) ([][]float64, error) {
	if len(texts) == 0 {
		return nil, errors.New("texts are required")
	}

	embeddings, err := s.embedder.EmbedStrings(ctx, texts)
	if err != nil {
		return nil, fmt.Errorf("failed to embed texts: %w", err)
	}

	return embeddings, nil
}

func (s *aiService) ModelName() string {
	return s.modelName
}
