package services

import (
	"context"

	"github.com/cloudwego/eino/schema"
)

type AIService interface {
	GenerateReply(ctx context.Context, messages []*schema.Message) (*schema.Message, error)
	StreamReply(ctx context.Context, messages []*schema.Message) (*schema.StreamReader[*schema.Message], error)
	EmbedStrings(ctx context.Context, texts []string) ([][]float64, error)
	ModelName() string
}
