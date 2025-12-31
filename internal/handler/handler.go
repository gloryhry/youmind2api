package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/valyala/fasthttp"
	"youmind2api/internal/client"
	"youmind2api/internal/config"
	"youmind2api/internal/models"
	"youmind2api/internal/sse"
)

// Handler HTTP 请求处理器
type Handler struct {
	cfg         *config.Config
	youmind     *client.YouMindClient
}

// NewHandler 创建新的处理器
func NewHandler(cfg *config.Config) *Handler {
	return &Handler{
		cfg:     cfg,
		youmind: client.NewYouMindClient(cfg),
	}
}

// HandleRequest 主路由处理
func (h *Handler) HandleRequest(ctx *fasthttp.RequestCtx) {
	// CORS 支持
	if h.cfg.EnableCORS {
		ctx.Response.Header.Set("Access-Control-Allow-Origin", "*")
		ctx.Response.Header.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		ctx.Response.Header.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if string(ctx.Method()) == "OPTIONS" {
			ctx.SetStatusCode(fasthttp.StatusOK)
			return
		}
	}

	path := string(ctx.Path())

	switch {
	case strings.HasPrefix(path, "/v1/models"):
		h.handleModels(ctx)
	case path == "/v1/chat/completions" && string(ctx.Method()) == "POST":
		h.handleChatCompletion(ctx)
	// Gemini API 兼容端点
	case strings.Contains(path, ":generateContent") && string(ctx.Method()) == "POST":
		h.handleGeminiGenerateContent(ctx, false)
	case strings.Contains(path, ":streamGenerateContent") && string(ctx.Method()) == "POST":
		h.handleGeminiGenerateContent(ctx, true)
	case path == "/health" && h.cfg.EnableHealthCheck:
		h.handleHealth(ctx)
	default:
		h.sendError(ctx, fasthttp.StatusNotFound, fmt.Sprintf("路径 '%s' 不存在", path))
	}
}

// handleHealth 健康检查
func (h *Handler) handleHealth(ctx *fasthttp.RequestCtx) {
	ctx.SetContentType("application/json")
	ctx.SetBodyString(`{"status":"ok"}`)
}

// handleModels 处理模型列表请求
func (h *Handler) handleModels(ctx *fasthttp.RequestCtx) {
	path := string(ctx.Path())
	ctx.SetContentType("application/json")

	if path == "/v1/models" && string(ctx.Method()) == "GET" {
		allModels := models.GetAllModels()
		response := models.ModelList{
			Object: "list",
			Data:   allModels,
		}
		json.NewEncoder(ctx).Encode(response)
		return
	}

	// 获取特定模型
	if strings.HasPrefix(path, "/v1/models/") && string(ctx.Method()) == "GET" {
		modelID := strings.TrimPrefix(path, "/v1/models/")
		info, ok := models.GetModelInfo(modelID)
		if !ok {
			h.sendError(ctx, fasthttp.StatusNotFound, fmt.Sprintf("模型 '%s' 不存在", modelID))
			return
		}

		model := models.OpenAIModel{
			ID:         modelID,
			Object:     "model",
			Created:    1700000000,
			OwnedBy:    info.From,
			Permission: []string{},
			Root:       modelID,
			Parent:     nil,
		}
		json.NewEncoder(ctx).Encode(model)
		return
	}

	h.sendError(ctx, fasthttp.StatusNotFound, "未找到请求的资源")
}

// handleChatCompletion 处理聊天完成请求
func (h *Handler) handleChatCompletion(ctx *fasthttp.RequestCtx) {
	log.Println("🚀 开始处理聊天完成请求")

	var req models.ChatCompletionRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		h.sendError(ctx, fasthttp.StatusBadRequest, "无效的请求体")
		return
	}

	model := req.Model
	if model == "" {
		model = "gpt-4o"
	}

	log.Printf("📝 请求参数: 模型=%s, 流式=%v, 消息数=%d", model, req.Stream, len(req.Messages))

	// 验证模型
	modelInfo, ok := models.GetModelInfo(model)
	if !ok {
		h.sendError(ctx, fasthttp.StatusBadRequest,
			fmt.Sprintf("模型 '%s' 不存在。可用模型数: %d", model, len(models.ModelDefinitions)))
		return
	}
	log.Printf("🎯 模型类型: %s (%s)", modelInfo.Type, modelInfo.Title)

	// 验证消息
	if len(req.Messages) == 0 {
		h.sendError(ctx, fasthttp.StatusBadRequest, "消息列表不能为空")
		return
	}

	lastMessage := req.Messages[len(req.Messages)-1]
	if lastMessage.Role != "user" {
		h.sendError(ctx, fasthttp.StatusBadRequest, "最后一条消息必须来自用户")
		return
	}

	if len(req.Messages) > 1 {
		log.Printf("⚠️  检测到多轮对话 (%d 条消息)，仅使用最后一条", len(req.Messages))
	}

	// 获取认证信息
	authCookie := h.getAuthCookie(ctx)
	if authCookie == "" {
		h.sendError(ctx, fasthttp.StatusUnauthorized, "缺少认证信息")
		return
	}

	// 获取 Board ID
	boardID, err := h.youmind.GetFirstBoardID(authCookie)
	if err != nil {
		log.Printf("❌ 获取 Board ID 失败: %v", err)
		h.sendError(ctx, fasthttp.StatusInternalServerError, "无法获取 Board ID")
		return
	}
	log.Printf("📌 使用 Board ID: %s", boardID)

	// 创建空白聊天
	chatID, err := h.youmind.CreateEmptyChat(authCookie, boardID)
	if err != nil {
		log.Printf("❌ 创建对话失败: %v", err)
		h.sendError(ctx, fasthttp.StatusInternalServerError, "创建对话失败")
		return
	}
	log.Printf("✅ 创建成功，Chat ID: %s", chatID)

	// 发送消息
	resp, err := h.youmind.SendMessageStreaming(authCookie, boardID, chatID, lastMessage.Content, model)
	if err != nil {
		log.Printf("❌ 发送消息失败: %v", err)
		h.sendError(ctx, fasthttp.StatusInternalServerError, "发送消息失败")
		return
	}
	defer fasthttp.ReleaseResponse(resp)

	log.Println("✅ 消息发送成功，开始处理响应")

	if req.Stream {
		h.handleStreamResponse(ctx, resp, model)
	} else {
		h.handleNonStreamResponse(ctx, resp, model, lastMessage.Content)
	}
}

// handleStreamResponse 处理流式响应
func (h *Handler) handleStreamResponse(ctx *fasthttp.RequestCtx, resp *fasthttp.Response, model string) {
	log.Println("🌊 开始流式传输...")

	ctx.SetContentType("text/event-stream")
	ctx.Response.Header.Set("Cache-Control", "no-cache")
	ctx.Response.Header.Set("Connection", "keep-alive")

	parser := sse.NewParser(resp.Body())
	events, err := parser.ParseAll()
	if err != nil {
		log.Printf("❌ SSE 解析错误: %v", err)
	}

	var buf bytes.Buffer
	for _, event := range events {
		openaiData := sse.ConvertToOpenAI(&event, true)
		if openaiData != nil {
			openaiData.Model = model
			data, _ := json.Marshal(openaiData)
			buf.WriteString("data: ")
			buf.Write(data)
			buf.WriteString("\n\n")
		}
	}
	buf.WriteString("data: [DONE]\n\n")

	ctx.Write(buf.Bytes())
	log.Printf("✅ 流式响应完成，共处理 %d 个事件", len(events))
}

// handleNonStreamResponse 处理非流式响应
func (h *Handler) handleNonStreamResponse(ctx *fasthttp.RequestCtx, resp *fasthttp.Response, model, userMessage string) {
	log.Println("📦 收集完整响应...")

	parser := sse.NewParser(resp.Body())
	events, err := parser.ParseAll()
	if err != nil {
		log.Printf("⚠️  SSE 解析警告: %v", err)
	}

	content, imageURL, messageID := sse.CollectFullResponse(events)

	// 组合最终内容
	finalContent := content
	if imageURL != "" {
		finalContent = fmt.Sprintf("%s\n\n![Generated Image](%s)\n\nImage URL: %s", content, imageURL, imageURL)
	}

	if messageID == "" {
		messageID = fmt.Sprintf("chatcmpl-%d", time.Now().UnixNano())
	}

	finishReason := "stop"
	response := models.ChatCompletionResponse{
		ID:      messageID,
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   model,
		Choices: []models.ChatCompletionChoice{{
			Index: 0,
			Message: &models.ChatMessage{
				Role:    "assistant",
				Content: finalContent,
			},
			FinishReason: &finishReason,
		}},
		Usage: &models.Usage{
			PromptTokens:     len(userMessage),
			CompletionTokens: len(finalContent),
			TotalTokens:      len(userMessage) + len(finalContent),
		},
	}

	log.Printf("📊 最终统计: 文本=%d字符, 图片=%v", len(content), imageURL != "")

	ctx.SetContentType("application/json")
	json.NewEncoder(ctx).Encode(response)
	log.Println("✅ 请求处理完成")
}

// getAuthCookie 获取认证 Cookie (OpenAI 格式使用 Authorization: Bearer)
func (h *Handler) getAuthCookie(ctx *fasthttp.RequestCtx) string {
	auth := string(ctx.Request.Header.Peek("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return h.cfg.AuthCookie
}

// getGeminiApiKey 获取 Gemini API Key (Gemini 格式使用 x-goog-api-key)
func (h *Handler) getGeminiApiKey(ctx *fasthttp.RequestCtx) string {
	apiKey := string(ctx.Request.Header.Peek("x-goog-api-key"))
	if apiKey != "" {
		return apiKey
	}
	// 兼容 Authorization: Bearer 格式
	auth := string(ctx.Request.Header.Peek("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return h.cfg.AuthCookie
}

// sendError 发送错误响应
func (h *Handler) sendError(ctx *fasthttp.RequestCtx, statusCode int, message string) {
	ctx.SetStatusCode(statusCode)
	ctx.SetContentType("application/json")
	response := models.ErrorResponse{
		Error: models.ErrorDetail{Message: message},
	}
	json.NewEncoder(ctx).Encode(response)
}

// sendGeminiError 发送 Gemini 格式错误响应
func (h *Handler) sendGeminiError(ctx *fasthttp.RequestCtx, statusCode int, message string) {
	ctx.SetStatusCode(statusCode)
	ctx.SetContentType("application/json")
	response := models.GeminiErrorResponse{
		Error: models.GeminiErrorDetail{
			Code:    statusCode,
			Message: message,
			Status:  "INVALID_ARGUMENT",
		},
	}
	json.NewEncoder(ctx).Encode(response)
}

// extractModelFromPath 从 Gemini API 路径中提取模型名
// 路径格式: /v1beta/models/{model}:generateContent 或 /v1beta/models/{model}:streamGenerateContent
func extractModelFromPath(path string) string {
	re := regexp.MustCompile(`/models/([^/:]+)`)
	matches := re.FindStringSubmatch(path)
	if len(matches) > 1 {
		return matches[1]
	}
	return ""
}

// handleGeminiGenerateContent 处理 Gemini API 请求
func (h *Handler) handleGeminiGenerateContent(ctx *fasthttp.RequestCtx, isStream bool) {
	log.Printf("🚀 开始处理 Gemini API 请求 (流式=%v)", isStream)

	// 从路径提取模型
	path := string(ctx.Path())
	model := extractModelFromPath(path)
	if model == "" {
		model = "gpt-4o" // 默认模型
	}
	log.Printf("📝 Gemini 请求: 模型=%s, 流式=%v", model, isStream)

	// 解析请求体
	var req models.GeminiRequest
	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		h.sendGeminiError(ctx, fasthttp.StatusBadRequest, "无效的请求体")
		return
	}

	// 提取文本内容
	message := models.ExtractTextFromGeminiRequest(&req)
	if message == "" {
		h.sendGeminiError(ctx, fasthttp.StatusBadRequest, "请求内容不能为空")
		return
	}

	// 验证模型
	modelInfo, ok := models.GetModelInfo(model)
	if !ok {
		// 尝试使用默认模型
		log.Printf("⚠️  模型 '%s' 不存在，使用默认模型 gpt-4o", model)
		model = "gpt-4o"
		modelInfo, _ = models.GetModelInfo(model)
	}
	log.Printf("🎯 模型类型: %s (%s)", modelInfo.Type, modelInfo.Title)

	// 获取认证信息 (Gemini 使用 x-goog-api-key 头)
	authCookie := h.getGeminiApiKey(ctx)
	if authCookie == "" {
		h.sendGeminiError(ctx, fasthttp.StatusUnauthorized, "缺少认证信息，请在 x-goog-api-key 头中提供 API Key")
		return
	}

	// 获取 Board ID
	boardID, err := h.youmind.GetFirstBoardID(authCookie)
	if err != nil {
		log.Printf("❌ 获取 Board ID 失败: %v", err)
		h.sendGeminiError(ctx, fasthttp.StatusInternalServerError, "无法获取 Board ID")
		return
	}
	log.Printf("📌 使用 Board ID: %s", boardID)

	// 创建空白聊天
	chatID, err := h.youmind.CreateEmptyChat(authCookie, boardID)
	if err != nil {
		log.Printf("❌ 创建对话失败: %v", err)
		h.sendGeminiError(ctx, fasthttp.StatusInternalServerError, "创建对话失败")
		return
	}
	log.Printf("✅ 创建成功，Chat ID: %s", chatID)

	// 发送消息
	resp, err := h.youmind.SendMessageStreaming(authCookie, boardID, chatID, message, model)
	if err != nil {
		log.Printf("❌ 发送消息失败: %v", err)
		h.sendGeminiError(ctx, fasthttp.StatusInternalServerError, "发送消息失败")
		return
	}
	defer fasthttp.ReleaseResponse(resp)

	log.Println("✅ 消息发送成功，开始处理响应")

	if isStream {
		h.handleGeminiStreamResponse(ctx, resp, model)
	} else {
		h.handleGeminiNonStreamResponse(ctx, resp, model, message)
	}
}

// handleGeminiStreamResponse 处理 Gemini 流式响应
func (h *Handler) handleGeminiStreamResponse(ctx *fasthttp.RequestCtx, resp *fasthttp.Response, model string) {
	log.Println("🌊 开始 Gemini 流式传输...")

	ctx.SetContentType("text/event-stream")
	ctx.Response.Header.Set("Cache-Control", "no-cache")
	ctx.Response.Header.Set("Connection", "keep-alive")

	parser := sse.NewParser(resp.Body())
	events, err := parser.ParseAll()
	if err != nil {
		log.Printf("❌ SSE 解析错误: %v", err)
	}

	var buf bytes.Buffer
	for _, event := range events {
		geminiData := sse.ConvertToGeminiStream(&event)
		if geminiData != nil {
			geminiData.ModelVersion = model
			data, _ := json.Marshal(geminiData)
			buf.WriteString("data: ")
			buf.Write(data)
			buf.WriteString("\n\n")
		}
	}

	ctx.Write(buf.Bytes())
	log.Printf("✅ Gemini 流式响应完成，共处理 %d 个事件", len(events))
}

// handleGeminiNonStreamResponse 处理 Gemini 非流式响应
func (h *Handler) handleGeminiNonStreamResponse(ctx *fasthttp.RequestCtx, resp *fasthttp.Response, model, userMessage string) {
	log.Println("📦 收集 Gemini 完整响应...")

	parser := sse.NewParser(resp.Body())
	events, err := parser.ParseAll()
	if err != nil {
		log.Printf("⚠️  SSE 解析警告: %v", err)
	}

	response := sse.CollectGeminiResponse(events, len(userMessage))
	response.ModelVersion = model

	log.Printf("📊 Gemini 响应统计: %d 个候选项", len(response.Candidates))

	ctx.SetContentType("application/json")
	json.NewEncoder(ctx).Encode(response)
	log.Println("✅ Gemini 请求处理完成")
}

