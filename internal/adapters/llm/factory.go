package llm

import (
	"jarvis/internal/adapters/llm/openai"
	"jarvis/internal/domain"
	"jarvis/internal/ports"
)

type ProviderFactory struct{}

func NewProviderFactory() *ProviderFactory {
	return &ProviderFactory{}
}

func (f *ProviderFactory) New(
	profile domain.ProviderProfile,
	apiKey string,
) ports.ChatProvider {
	return openai.NewProvider(profile, apiKey)
}
