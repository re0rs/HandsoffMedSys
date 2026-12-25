package llm

import "fmt"

// Provider LLM提供商
type Provider string

const (
	ProviderOpenAI  Provider = "openai"
	ProviderAzure   Provider = "azure"
	ProviderQianwen Provider = "qianwen"  // 通义千问
	ProviderZhipu   Provider = "zhipu"    // 智谱AI
	ProviderOllama  Provider = "ollama"   // 本地Ollama
	ProviderDeepSeek Provider = "deepseek" // DeepSeek
)

// DefaultBaseURLs 各提供商的默认BaseURL
var DefaultBaseURLs = map[Provider]string{
	ProviderOpenAI:   "https://api.openai.com/v1",
	ProviderAzure:    "", // Azure需要自定义endpoint
	ProviderQianwen:  "https://dashscope.aliyuncs.com/compatible-mode/v1",
	ProviderZhipu:    "https://open.bigmodel.cn/api/paas/v4",
	ProviderOllama:   "http://localhost:11434/v1",
	ProviderDeepSeek: "https://api.deepseek.com/v1",
}

// DefaultModels 各提供商的默认模型
var DefaultModels = map[Provider]string{
	ProviderOpenAI:   "gpt-4o",
	ProviderAzure:    "gpt-4o",
	ProviderQianwen:  "qwen-plus",
	ProviderZhipu:    "glm-4",
	ProviderOllama:   "llama3.1",
	ProviderDeepSeek: "deepseek-chat",
}

// NewClient 根据配置创建LLM客户端
func NewClient(cfg *Config) (Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}

	provider := Provider(cfg.Provider)

	// 设置默认BaseURL
	if cfg.BaseURL == "" {
		if defaultURL, ok := DefaultBaseURLs[provider]; ok {
			cfg.BaseURL = defaultURL
		} else {
			return nil, fmt.Errorf("unknown provider: %s", cfg.Provider)
		}
	}

	// 设置默认模型
	if cfg.Model == "" {
		if defaultModel, ok := DefaultModels[provider]; ok {
			cfg.Model = defaultModel
		}
	}

	// 设置默认温度
	if cfg.Temperature == 0 {
		cfg.Temperature = 0.7
	}

	// 设置默认最大token数
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 2048
	}

	// 所有支持的提供商都兼容OpenAI API格式
	switch provider {
	case ProviderOpenAI, ProviderAzure, ProviderQianwen, ProviderZhipu, ProviderOllama, ProviderDeepSeek:
		return NewOpenAICompatibleClient(cfg), nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", cfg.Provider)
	}
}

// MustNewClient 创建LLM客户端，失败时panic
func MustNewClient(cfg *Config) Client {
	client, err := NewClient(cfg)
	if err != nil {
		panic(err)
	}
	return client
}
