package models

// GeminiRequest Gemini API generateContent 请求
type GeminiRequest struct {
	Contents         []GeminiContent         `json:"contents"`
	GenerationConfig *GeminiGenerationConfig `json:"generationConfig,omitempty"`
	SystemInstruction *GeminiContent         `json:"systemInstruction,omitempty"`
}

// GeminiContent 内容部分
type GeminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []GeminiPart `json:"parts"`
}

// GeminiPart 内容片段（支持文本、内联数据、文件数据）
type GeminiPart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *GeminiInlineData `json:"inline_data,omitempty"`
	FileData   *GeminiFileData   `json:"file_data,omitempty"`
}

// GeminiInlineData 内联数据（base64 编码）
type GeminiInlineData struct {
	MimeType string `json:"mime_type"`
	Data     string `json:"data"`
}

// GeminiFileData 文件数据（URL 形式）
type GeminiFileData struct {
	MimeType string `json:"mime_type,omitempty"`
	FileUri  string `json:"file_uri"`
}

// GeminiGenerationConfig 生成配置
type GeminiGenerationConfig struct {
	Temperature        *float64 `json:"temperature,omitempty"`
	TopP               *float64 `json:"topP,omitempty"`
	TopK               *int     `json:"topK,omitempty"`
	MaxOutputTokens    *int     `json:"maxOutputTokens,omitempty"`
	StopSequences      []string `json:"stopSequences,omitempty"`
	ResponseModalities []string `json:"responseModalities,omitempty"`
}

// GeminiResponse Gemini API 响应
type GeminiResponse struct {
	Candidates    []GeminiCandidate `json:"candidates"`
	UsageMetadata *GeminiUsage      `json:"usageMetadata,omitempty"`
	ModelVersion  string            `json:"modelVersion,omitempty"`
}

// GeminiCandidate 候选响应
type GeminiCandidate struct {
	Content       GeminiContent `json:"content"`
	FinishReason  string        `json:"finishReason,omitempty"`
	Index         int           `json:"index"`
	SafetyRatings []interface{} `json:"safetyRatings,omitempty"`
}

// GeminiUsage 使用统计
type GeminiUsage struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// GeminiErrorResponse Gemini API 错误响应
type GeminiErrorResponse struct {
	Error GeminiErrorDetail `json:"error"`
}

// GeminiErrorDetail Gemini 错误详情
type GeminiErrorDetail struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// ExtractTextFromGeminiRequest 从 Gemini 请求中提取文本内容
func ExtractTextFromGeminiRequest(req *GeminiRequest) string {
	if len(req.Contents) == 0 {
		return ""
	}
	// 获取最后一条用户消息
	lastContent := req.Contents[len(req.Contents)-1]
	for _, part := range lastContent.Parts {
		if part.Text != "" {
			return part.Text
		}
	}
	return ""
}

// IsImageGenerationRequest 判断是否为图像生成请求
func IsImageGenerationRequest(req *GeminiRequest) bool {
	if req.GenerationConfig == nil {
		return false
	}
	for _, modality := range req.GenerationConfig.ResponseModalities {
		if modality == "IMAGE" || modality == "Image" || modality == "image" {
			return true
		}
	}
	return false
}
