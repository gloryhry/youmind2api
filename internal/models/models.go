package models

// ModelDefinition 模型定义
type ModelDefinition struct {
	Title            string `json:"title"`
	Type             string `json:"type"` // chat, reasoning, image
	From             string `json:"from"`
	InputTokenLimit  int    `json:"input_token_limit"`
	OutputTokenLimit int    `json:"output_token_limit"`
}

// OpenAIModel OpenAI格式的模型
type OpenAIModel struct {
	ID         string   `json:"id"`
	Object     string   `json:"object"`
	Created    int64    `json:"created"`
	OwnedBy    string   `json:"owned_by"`
	Permission []string `json:"permission"`
	Root       string   `json:"root"`
	Parent     *string  `json:"parent"`
}

// ModelList 模型列表响应
type ModelList struct {
	Object string        `json:"object"`
	Data   []OpenAIModel `json:"data"`
}

// ModelDefinitions 所有模型定义
var ModelDefinitions = map[string]ModelDefinition{
	// OpenAI 模型
	"gpt-4o": {
		Title: "GPT-4o", Type: "chat", From: "openai",
		InputTokenLimit: 128000, OutputTokenLimit: 16384,
	},
	"gpt-4o-mini": {
		Title: "GPT-4o mini", Type: "chat", From: "openai",
		InputTokenLimit: 128000, OutputTokenLimit: 16384,
	},
	"o4-mini": {
		Title: "o4-mini", Type: "reasoning", From: "openai",
		InputTokenLimit: 200000, OutputTokenLimit: 100000,
	},
	"gpt-4.1": {
		Title: "GPT-4.1", Type: "chat", From: "openai",
		InputTokenLimit: 1000000, OutputTokenLimit: 32768,
	},
	"gpt-5-mini": {
		Title: "GPT-5 mini", Type: "reasoning", From: "openai",
		InputTokenLimit: 400000, OutputTokenLimit: 128000,
	},
	"gpt-5-nano": {
		Title: "GPT-5 nano", Type: "reasoning", From: "openai",
		InputTokenLimit: 400000, OutputTokenLimit: 128000,
	},
	"gpt-image-1": {
		Title: "GPT Image 1", Type: "image", From: "openai",
		InputTokenLimit: 128000, OutputTokenLimit: 0,
	},

	// Anthropic Claude 模型
	"claude-3-5-haiku": {
		Title: "Claude 3.5 Haiku", Type: "chat", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 8192,
	},
	"claude-3-7-sonnet": {
		Title: "Claude 3.7 Sonnet", Type: "chat", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 64000,
	},
	"claude-4-sonnet": {
		Title: "Claude Sonnet 4", Type: "reasoning", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 64000,
	},
	"claude-4-sonnet-reasoning": {
		Title: "Claude Sonnet 4", Type: "reasoning", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 64000,
	},
	"claude-4-5-haiku": {
		Title: "Claude Haiku 4.5", Type: "chat", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 64000,
	},
	"claude-4-5-sonnet": {
		Title: "Claude Sonnet 4.5", Type: "reasoning", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 64000,
	},
	"claude-4-5-sonnet-reasoning": {
		Title: "Claude Sonnet 4.5", Type: "reasoning", From: "anthropic",
		InputTokenLimit: 200000, OutputTokenLimit: 64000,
	},

	// DeepSeek 模型
	"deepseek/deepseek-r1": {
		Title: "DeepSeek R1", Type: "reasoning", From: "deepseek",
		InputTokenLimit: 64000, OutputTokenLimit: 8000,
	},

	// Google Gemini 模型
	"gemini-2.5-pro": {
		Title: "Gemini 2.5 Pro", Type: "reasoning", From: "google",
		InputTokenLimit: 1000000, OutputTokenLimit: 65535,
	},
	"gemini-2.5-flash": {
		Title: "Gemini 2.5 Flash", Type: "chat", From: "google",
		InputTokenLimit: 1000000, OutputTokenLimit: 65535,
	},
	"gemini-2.5-flash-image-preview": {
		Title: "Nano Banana", Type: "image", From: "vertexai",
		InputTokenLimit: 32000, OutputTokenLimit: 0,
	},
	"gemini-3-pro-image-preview": {
		Title: "Nano Banana Pro", Type: "image", From: "vertexai",
		InputTokenLimit: 64000, OutputTokenLimit: 0,
	},

	// 其他模型
	"qwen-turbo": {
		Title: "Qwen Turbo", Type: "chat", From: "qwen",
		InputTokenLimit: 1000000, OutputTokenLimit: 8192,
	},
	"jimeng-t2i-v4.0": {
		Title: "JiMeng 4.0", Type: "image", From: "volcengine",
		InputTokenLimit: 0, OutputTokenLimit: 0,
	},
	"grok-4-fast": {
		Title: "Grok 4 Fast", Type: "chat", From: "xai",
		InputTokenLimit: 128000, OutputTokenLimit: 16384,
	},
	"kimi-k2": {
		Title: "Kimi K2", Type: "chat", From: "moonshot",
		InputTokenLimit: 262144, OutputTokenLimit: 30000,
	},
	"kimi-k2-thinking": {
		Title: "Kimi K2 Thinking", Type: "reasoning", From: "moonshot",
		InputTokenLimit: 262144, OutputTokenLimit: 30000,
	},
	"minimax-m2": {
		Title: "MiniMax M2", Type: "chat", From: "minimax",
		InputTokenLimit: 204800, OutputTokenLimit: 8190,
	},
}

// GetAllModels 获取所有模型列表（OpenAI格式）
func GetAllModels() []OpenAIModel {
	models := make([]OpenAIModel, 0, len(ModelDefinitions))
	for id, info := range ModelDefinitions {
		models = append(models, OpenAIModel{
			ID:         id,
			Object:     "model",
			Created:    1700000000,
			OwnedBy:    info.From,
			Permission: []string{},
			Root:       id,
			Parent:     nil,
		})
	}
	return models
}

// GetModelInfo 获取模型信息
func GetModelInfo(modelID string) (ModelDefinition, bool) {
	info, ok := ModelDefinitions[modelID]
	return info, ok
}

// IsImageModel 判断是否为图像生成模型
func IsImageModel(modelID string) bool {
	info, ok := ModelDefinitions[modelID]
	return ok && info.Type == "image"
}
