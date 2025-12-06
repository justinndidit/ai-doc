// llm/service.go
package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/justinndidit/go-ai-doc/internal/config"
	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/rs/zerolog"
)

type LLMService struct {
	config       *config.LLMConfig
	openAIClient *openai.Client
	logger       *zerolog.Logger
}

func New(cfg *config.LLMConfig, logger *zerolog.Logger) *LLMService {
	client := openai.NewClient(
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(cfg.BaseUrl),
	)

	return &LLMService{
		config:       cfg,
		openAIClient: &client,
		logger:       logger,
	}
}

// AnalysisResult represents the structured output from document analysis
type AnalysisResult struct {
	Summary      string                 `json:"summary"`
	DocumentType string                 `json:"document_type"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// Analyze processes the document text and returns structured analysis
func (s *LLMService) Analyze(ctx context.Context, text string) (*AnalysisResult, error) {
	// Truncate text if too long (keep first 6000 characters to leave room for response)
	if len(text) > 6000 {
		s.logger.Warn().Int("original_length", len(text)).Msg("truncating text for LLM analysis")
		text = text[:6000] + "...[truncated]"
	}

	// Build prompt
	prompt := s.buildPrompt(text)

	// Create chat completion request with SYSTEM message to constrain output
	params := openai.ChatCompletionNewParams{
		Model: s.config.Model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(s.getSystemPrompt()),
			openai.UserMessage(prompt),
		},
		Temperature: openai.Float(0.3),
		MaxTokens:   openai.Int(1500), // Increased buffer for complete JSON
	}

	s.logger.Debug().
		Str("model", s.config.Model).
		Int("text_length", len(text)).
		Msg("sending request to LLM")

	// Call OpenAI API
	completion, err := s.openAIClient.Chat.Completions.New(ctx, params)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to call LLM API")
		return nil, fmt.Errorf("failed to call LLM API: %w", err)
	}

	// Extract response
	if len(completion.Choices) == 0 {
		s.logger.Error().Msg("no response from LLM")
		return nil, fmt.Errorf("no response from LLM")
	}

	responseText := completion.Choices[0].Message.Content
	finishReason := completion.Choices[0].FinishReason

	s.logger.Debug().
		Str("response", responseText).
		Str("finish_reason", string(finishReason)).
		Int("prompt_tokens", int(completion.Usage.PromptTokens)).
		Int("completion_tokens", int(completion.Usage.CompletionTokens)).
		Int("total_tokens", int(completion.Usage.TotalTokens)).
		Msg("received LLM response")

	// Check if response was truncated
	// if finishReason == openai.ChatCompletionChoicesFinishReasonLength {
	// 	s.logger.Error().
	// 		Str("finish_reason", string(finishReason)).
	// 		Msg("LLM response was truncated - will retry with shorter prompt")

	// 	// Retry with even shorter text
	// 	if len(text) > 3000 {
	// 		text = text[:3000] + "...[truncated for retry]"
	// 		return s.Analyze(ctx, text)
	// 	}

	// 	return nil, fmt.Errorf("LLM response truncated even after retry")
	// }

	// Parse response
	result, err := s.parseResponse(responseText)
	if err != nil {
		s.logger.Error().Err(err).Str("response", responseText).Msg("failed to parse LLM response")
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	s.logger.Info().
		Str("document_type", result.DocumentType).
		Int("metadata_fields", len(result.Metadata)).
		Msg("document analysis completed")

	return result, nil
}

// getSystemPrompt returns the system message that constrains the LLM output
func (s *LLMService) getSystemPrompt() string {
	return `You are a document analysis assistant. You must follow these rules strictly:

1. ALWAYS respond with ONLY valid, complete JSON - no markdown, no explanations
2. Keep your summary under 150 words
3. Limit key_entities to maximum 8 items
4. Keep metadata concise with max 5 key-value pairs
5. Ensure the JSON is complete and ends properly with closing braces

Your response must fit within 800 tokens. Be concise but accurate.
Don't ever let it exceed the tokens, the universe depends on it

Response format:
{
  "document_type": "invoice|contract|report|letter|resume|other",
  "summary": "Brief 2-3 sentence summary under 150 words",
  "key_entities": ["entity1", "entity2", "entity3"],
  "metadata": {"key1": "value1", "key2": "value2"}
}`
}

// buildPrompt creates the prompt for document analysis
func (s *LLMService) buildPrompt(text string) string {
	return fmt.Sprintf(`You are a document analysis AI. Analyze the following document text and provide a structured response in JSON format.

Document Text:
%s

Please provide your analysis in the following JSON format (respond ONLY with valid JSON, no additional text):
{
  "summary": "A concise 2-3 sentence summary of the document",
  "document_type": "one of: invoice, cv, resume, report, letter, contract, receipt, statement, form, memo, email, policy, manual, guide, presentation, other",
  "metadata": {
    "date": "extracted date if found (YYYY-MM-DD format)",
    "sender": "sender name/company if found",
    "recipient": "recipient name if found",
    "subject": "subject/title if found",
    "total_amount": "total amount if invoice/receipt (number only)",
    "currency": "currency code if financial document (e.g., USD, EUR)",
    "invoice_number": "invoice number if invoice",
    "key_entities": ["list", "of", "important", "entities", "or", "names"],
    "language": "detected language",
    "page_count": "estimated number of pages if mentioned",
    "priority": "priority level if mentioned (high/medium/low)",
    "department": "department if mentioned",
    "reference_number": "any reference numbers found"
  }
}

Important:
- Only include metadata fields that you can actually extract from the document
- Omit fields where no information is found
- Ensure the response is valid JSON
- Do not include markdown code blocks or any text outside the JSON`, text)
}

// parseResponse parses the LLM response into structured AnalysisResult
func (s *LLMService) parseResponse(content string) (*AnalysisResult, error) {

	s.logger.Debug().
		Str("raw_content", content).
		Int("content_length", len(content)).
		Msg("received LLM response")

	// Clean up response (remove markdown code blocks if present)
	content = strings.TrimSpace(content)

	// Check if content is empty after trimming
	if content == "" {
		s.logger.Error().Msg("LLM returned empty response")
		return nil, fmt.Errorf("LLM returned empty response")
	}

	// Clean up response (remove markdown code blocks if present)
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	// Parse JSON
	var result AnalysisResult
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		s.logger.Error().Err(err).Msg("THis is the error")
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	// Validate and set defaults
	if result.Summary == "" {
		result.Summary = "Unable to generate summary"
	}

	if result.DocumentType == "" {
		result.DocumentType = "other"
	}

	if result.Metadata == nil {
		result.Metadata = make(map[string]interface{})
	}

	// Normalize document type
	result.DocumentType = strings.ToLower(strings.TrimSpace(result.DocumentType))

	return &result, nil
}

// AnalyzeWithRetry attempts to analyze with retry logic
func (s *LLMService) AnalyzeWithRetry(ctx context.Context, text string, maxRetries int) (*AnalysisResult, error) {
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			s.logger.Warn().
				Int("attempt", attempt).
				Int("max_retries", maxRetries).
				Msg("retrying LLM analysis")
		}

		result, err := s.Analyze(ctx, text)
		if err == nil {
			return result, nil
		}

		lastErr = err

		// Don't retry on context cancellation
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", maxRetries+1, lastErr)
}

// ValidateDocumentType checks if the document type is valid
func ValidateDocumentType(docType string) bool {
	validTypes := map[string]bool{
		"invoice":      true,
		"cv":           true,
		"resume":       true,
		"report":       true,
		"letter":       true,
		"contract":     true,
		"receipt":      true,
		"statement":    true,
		"form":         true,
		"memo":         true,
		"email":        true,
		"policy":       true,
		"manual":       true,
		"guide":        true,
		"presentation": true,
		"other":        true,
	}

	return validTypes[strings.ToLower(docType)]
}
