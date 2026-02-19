package gemini

import (
	"context"
	"fmt"

	"google.golang.org/genai"
)

type Client struct {
	client *genai.Client
	model  string
}

type GeminiClient interface {
	AskBoardGameQuestion(ctx context.Context, game, question, language string, pdfData []byte) (string, error)
}

func NewClient(apiKey string) (*Client, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, err
	}

	return &Client{
		client: client,
		model:  "gemini-2.5-flash",
	}, nil
}

func (c *Client) AskBoardGameQuestion(ctx context.Context, game, question, language string, pdfData []byte) (string, error) {
	if c.client == nil {
		return "", fmt.Errorf("GEMINI_API_KEY not set")
	}

	var parts []*genai.Part

	if len(pdfData) > 0 {
		parts = append(parts, &genai.Part{
			InlineData: &genai.Blob{
				MIMEType: "application/pdf",
				Data:     pdfData,
			},
		})
	}

	langPrompt := ""
	switch language {
	case "de":
		langPrompt = "Antworte auf Deutsch."
	case "en":
		langPrompt = "Answer in English."
	}

	prompt := fmt.Sprintf("You are an expert on the board game %s. Based on the rulebook provided, answer the following question. Please give references to the rulebook if able and give the answer in a very concise way. %s\n\n%s", game, question, langPrompt)
	parts = append(parts, &genai.Part{Text: prompt})

	result, err := c.client.Models.GenerateContent(ctx, c.model, []*genai.Content{{Parts: parts}}, nil)
	if err != nil {
		return "", err
	}

	if len(result.Candidates) == 0 || len(result.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response from Gemini")
	}

	return result.Candidates[0].Content.Parts[0].Text, nil
}
