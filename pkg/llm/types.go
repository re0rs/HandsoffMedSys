// Package llm 提供LLM（大语言模型）服务的抽象层
package llm

import "context"

// Role 消息角色
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

// Message 聊天消息
type Message struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Messages    []Message `json:"messages"`
	Model       string    `json:"model,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	TopP        float64   `json:"top_p,omitempty"`
	Stream      bool      `json:"stream,omitempty"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	ID      string   `json:"id"`
	Content string   `json:"content"`
	Model   string   `json:"model"`
	Usage   Usage    `json:"usage"`
	Choices []Choice `json:"choices,omitempty"`
}

// Choice 响应选项
type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

// Usage token使用统计
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// StreamChunk 流式响应块
type StreamChunk struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Done    bool   `json:"done"`
}

// Client LLM客户端接口
type Client interface {
	// Chat 发送聊天请求并获取响应
	Chat(ctx context.Context, req *ChatRequest) (*ChatResponse, error)

	// ChatStream 发送聊天请求并获取流式响应
	ChatStream(ctx context.Context, req *ChatRequest) (<-chan StreamChunk, error)

	// Name 返回客户端名称
	Name() string

	// Available 检查服务是否可用
	Available(ctx context.Context) bool
}

// Config LLM配置
type Config struct {
	Provider    string  `yaml:"provider" mapstructure:"provider"`       // openai, azure, qianwen, zhipu, ollama
	APIKey      string  `yaml:"api_key" mapstructure:"api_key"`         // API密钥
	BaseURL     string  `yaml:"base_url" mapstructure:"base_url"`       // API基础URL
	Model       string  `yaml:"model" mapstructure:"model"`             // 默认模型
	Temperature float64 `yaml:"temperature" mapstructure:"temperature"` // 默认温度
	MaxTokens   int     `yaml:"max_tokens" mapstructure:"max_tokens"`   // 默认最大token数
	Timeout     int     `yaml:"timeout" mapstructure:"timeout"`         // 超时时间（秒）
}
