package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// OpenAICompatibleClient OpenAI兼容的LLM客户端
// 支持OpenAI、Azure OpenAI、通义千问、智谱AI等兼容OpenAI API的服务
type OpenAICompatibleClient struct {
	config     *Config
	httpClient *http.Client
}

// NewOpenAICompatibleClient 创建OpenAI兼容客户端
func NewOpenAICompatibleClient(cfg *Config) *OpenAICompatibleClient {
	timeout := 60
	if cfg.Timeout > 0 {
		timeout = cfg.Timeout
	}

	return &OpenAICompatibleClient{
		config: cfg,
		httpClient: &http.Client{
			Timeout: time.Duration(timeout) * time.Second,
		},
	}
}

// openAIRequest OpenAI API请求格式
type openAIRequest struct {
	Model       string        `json:"model"`
	Messages    []Message     `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
	TopP        float64       `json:"top_p,omitempty"`
	Stream      bool          `json:"stream,omitempty"`
}

// openAIResponse OpenAI API响应格式
type openAIResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int     `json:"index"`
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error,omitempty"`
}

// Chat 发送聊天请求
func (c *OpenAICompatibleClient) Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error) {
	// 使用请求中的模型或默认模型
	model := req.Model
	if model == "" {
		model = c.config.Model
	}

	// 使用请求中的温度或默认温度
	temperature := req.Temperature
	if temperature == 0 {
		temperature = c.config.Temperature
	}

	// 使用请求中的最大token数或默认值
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = c.config.MaxTokens
	}

	// 构建请求体
	apiReq := openAIRequest{
		Model:       model,
		Messages:    req.Messages,
		Temperature: temperature,
		MaxTokens:   maxTokens,
		TopP:        req.TopP,
		Stream:      false,
	}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// 构建HTTP请求
	url := c.config.BaseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// 解析响应
	var apiResp openAIResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// 检查错误
	if apiResp.Error != nil {
		return nil, fmt.Errorf("API error: %s (type: %s, code: %s)",
			apiResp.Error.Message, apiResp.Error.Type, apiResp.Error.Code)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBody))
	}

	if len(apiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	// 构建响应
	choices := make([]Choice, len(apiResp.Choices))
	for i, ch := range apiResp.Choices {
		choices[i] = Choice{
			Index:        ch.Index,
			Message:      ch.Message,
			FinishReason: ch.FinishReason,
		}
	}

	return &ChatResponse{
		ID:      apiResp.ID,
		Content: apiResp.Choices[0].Message.Content,
		Model:   apiResp.Model,
		Usage: Usage{
			PromptTokens:     apiResp.Usage.PromptTokens,
			CompletionTokens: apiResp.Usage.CompletionTokens,
			TotalTokens:      apiResp.Usage.TotalTokens,
		},
		Choices: choices,
	}, nil
}

// ChatStream 发送流式聊天请求
func (c *OpenAICompatibleClient) ChatStream(ctx context.Context, req *ChatRequest) (<-chan StreamChunk, error) {
	// 使用请求中的模型或默认模型
	model := req.Model
	if model == "" {
		model = c.config.Model
	}

	// 构建请求体
	apiReq := openAIRequest{
		Model:       model,
		Messages:    req.Messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		TopP:        req.TopP,
		Stream:      true,
	}

	body, err := json.Marshal(apiReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// 构建HTTP请求
	url := c.config.BaseURL + "/chat/completions"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	// 发送请求
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(respBody))
	}

	// 创建输出通道
	ch := make(chan StreamChunk, 100)

	// 启动goroutine处理流式响应
	go func() {
		defer close(ch)
		defer resp.Body.Close()

		decoder := json.NewDecoder(resp.Body)
		for {
			select {
			case <-ctx.Done():
				return
			default:
				var chunk struct {
					ID      string `json:"id"`
					Choices []struct {
						Delta struct {
							Content string `json:"content"`
						} `json:"delta"`
						FinishReason string `json:"finish_reason"`
					} `json:"choices"`
				}

				if err := decoder.Decode(&chunk); err != nil {
					if err == io.EOF {
						ch <- StreamChunk{Done: true}
						return
					}
					return
				}

				if len(chunk.Choices) > 0 {
					ch <- StreamChunk{
						ID:      chunk.ID,
						Content: chunk.Choices[0].Delta.Content,
						Done:    chunk.Choices[0].FinishReason == "stop",
					}
					if chunk.Choices[0].FinishReason == "stop" {
						return
					}
				}
			}
		}
	}()

	return ch, nil
}

// Name 返回客户端名称
func (c *OpenAICompatibleClient) Name() string {
	return c.config.Provider
}

// Available 检查服务是否可用
func (c *OpenAICompatibleClient) Available(ctx context.Context) bool {
	// 简单的健康检查：发送一个最小请求
	_, err := c.Chat(ctx, &ChatRequest{
		Messages: []Message{
			{Role: RoleUser, Content: "hi"},
		},
		MaxTokens: 5,
	})
	return err == nil
}
