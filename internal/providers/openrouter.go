package providers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/sashabaranov/go-openai"
)

type OpenRouterProvider struct {
	client    *openai.Client
	modelName string
}

func NewOpenRouterProvider(apiKey, modelName string) Provider {
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = "https://openrouter.ai/api/v1"
	client := openai.NewClientWithConfig(config)
	return &OpenRouterProvider{
		client:    client,
		modelName: modelName,
	}
}

func (p *OpenRouterProvider) GenerateContent(prompt string, tools any) (*GenerateContentResponse, error) {
	ctx := context.Background()

	req := openai.ChatCompletionRequest{
		Model: p.modelName,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: "You are a helpful assistant."},
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
	}

	resp, err := p.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, err
	}

	ourResponse := &GenerateContentResponse{Parts: []Part{}}

	if len(resp.Choices) > 0 {
		message := resp.Choices[0].Message
		if message.Content != "" {
			ourResponse.Parts = append(ourResponse.Parts, Part{Text: message.Content})
		}
		if len(message.ToolCalls) > 0 {
			for _, toolCall := range message.ToolCalls {
				var args map[string]interface{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
					fmt.Fprintf(os.Stderr, "Warning: Could not unmarshal tool arguments: %v\n", err)
					continue
				}
				ourPart := Part{
					FunctionCall: &FunctionCall{Name: toolCall.Function.Name, Args: args},
				}
				ourResponse.Parts = append(ourResponse.Parts, ourPart)
			}
		}
	}
	return ourResponse, nil
}
