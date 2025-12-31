package client

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/valyala/fasthttp"
	"youmind2api/internal/config"
	"youmind2api/internal/models"
)

const (
	youmindCreateEmptyChatAPI = "https://youmind.com/api/v2/chatAssistant/createEmptyChat"
	youmindSendMessageAPI     = "https://youmind.com/api/v2/chatAssistant/sendMessage"
	youmindBoardsAPI          = "https://youmind.com/api/v1/listBoards"
)

// YouMindClient YouMind API 客户端（支持高并发）
type YouMindClient struct {
	httpClient *fasthttp.Client
	cfg        *config.Config
}

// 客户端池，复用连接
var clientPool = sync.Pool{
	New: func() interface{} {
		return &fasthttp.Client{
			MaxConnsPerHost:     512,
			MaxIdleConnDuration: 120 * time.Second,
			ReadTimeout:         30 * time.Second,
			WriteTimeout:        30 * time.Second,
		}
	},
}

// NewYouMindClient 创建新的 YouMind 客户端
func NewYouMindClient(cfg *config.Config) *YouMindClient {
	return &YouMindClient{
		httpClient: &fasthttp.Client{
			MaxConnsPerHost:     cfg.MaxConnsPerHost,
			MaxIdleConnDuration: time.Duration(cfg.IdleTimeout) * time.Second,
			ReadTimeout:         time.Duration(cfg.ReadTimeout) * time.Second,
			WriteTimeout:        time.Duration(cfg.WriteTimeout) * time.Second,
			MaxResponseBodySize: 100 * 1024 * 1024, // 100MB
		},
		cfg: cfg,
	}
}

// setCommonHeaders 设置公共请求头
func (c *YouMindClient) setCommonHeaders(req *fasthttp.Request, authCookie, referer string) {
	req.Header.SetContentType("application/json")
	req.Header.Set("Cookie", fmt.Sprintf("sb-flzdupptcpbcowdaetfq-auth-token=%s", authCookie))
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	req.Header.Set("Origin", "https://youmind.com")
	req.Header.Set("Referer", referer)
	req.Header.Set("x-client-type", "web")
}

// GetFirstBoardID 获取用户第一个 Board 的 ID
func (c *YouMindClient) GetFirstBoardID(authCookie string) (string, error) {
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(youmindBoardsAPI)
	req.Header.SetMethod(fasthttp.MethodPost)
	c.setCommonHeaders(req, authCookie, "https://youmind.com/boards")
	req.Header.Set("x-use-snake-case", "true")
	req.SetBody([]byte("{}"))

	if err := c.httpClient.Do(req, resp); err != nil {
		return "", fmt.Errorf("获取 Board 列表失败: %w", err)
	}

	if resp.StatusCode() != fasthttp.StatusOK {
		return "", fmt.Errorf("获取 Board 列表失败: HTTP %d", resp.StatusCode())
	}

	var boards []models.YouMindBoard
	if err := json.Unmarshal(resp.Body(), &boards); err != nil {
		return "", fmt.Errorf("解析 Board 列表失败: %w", err)
	}

	if len(boards) == 0 {
		return "", fmt.Errorf("用户没有任何 Board")
	}

	return boards[0].ID, nil
}

// CreateEmptyChat 创建空白聊天
func (c *YouMindClient) CreateEmptyChat(authCookie, boardID string) (string, error) {
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	defer fasthttp.ReleaseRequest(req)
	defer fasthttp.ReleaseResponse(resp)

	req.SetRequestURI(youmindCreateEmptyChatAPI)
	req.Header.SetMethod(fasthttp.MethodPost)
	c.setCommonHeaders(req, authCookie, fmt.Sprintf("https://youmind.com/boards/%s", boardID))

	payload := map[string]interface{}{
		"origin":   map[string]interface{}{"type": "board", "id": boardID},
		"board_id": boardID,
		"title":    "New chat",
	}
	body, _ := json.Marshal(payload)
	req.SetBody(body)

	if err := c.httpClient.Do(req, resp); err != nil {
		return "", fmt.Errorf("创建空白对话失败: %w", err)
	}

	if resp.StatusCode() != fasthttp.StatusOK {
		return "", fmt.Errorf("创建空白对话失败: HTTP %d, %s", resp.StatusCode(), string(resp.Body()))
	}

	var chatResp models.YouMindChatResponse
	if err := json.Unmarshal(resp.Body(), &chatResp); err != nil {
		return "", fmt.Errorf("解析聊天响应失败: %w", err)
	}

	return chatResp.ID, nil
}

// SendMessageStreaming 发送消息并返回 SSE 流（使用流式连接）
func (c *YouMindClient) SendMessageStreaming(authCookie, boardID, chatID, message, model string) (*fasthttp.Response, error) {
	req := fasthttp.AcquireRequest()
	resp := fasthttp.AcquireResponse()
	// 注意：调用者负责释放 resp

	req.SetRequestURI(youmindSendMessageAPI)
	req.Header.SetMethod(fasthttp.MethodPost)
	c.setCommonHeaders(req, authCookie, fmt.Sprintf("https://youmind.com/boards/%s", boardID))

	isImage := models.IsImageModel(model)
	payload := c.buildMessagePayload(boardID, chatID, message, model, isImage)
	body, _ := json.Marshal(payload)
	req.SetBody(body)

	// 使用 DoTimeout 处理流式响应
	if err := c.httpClient.DoTimeout(req, resp, 5*time.Minute); err != nil {
		fasthttp.ReleaseRequest(req)
		fasthttp.ReleaseResponse(resp)
		return nil, fmt.Errorf("发送消息失败: %w", err)
	}

	fasthttp.ReleaseRequest(req)

	if resp.StatusCode() != fasthttp.StatusOK {
		body := string(resp.Body())
		fasthttp.ReleaseResponse(resp)
		return nil, fmt.Errorf("发送消息失败: HTTP %d, %s", resp.StatusCode(), body)
	}

	return resp, nil
}

// buildMessagePayload 构建消息请求体
func (c *YouMindClient) buildMessagePayload(boardID, chatID, message, model string, isImage bool) models.YouMindSendMessagePayload {
	origin := map[string]interface{}{"type": "board", "id": boardID}

	payload := models.YouMindSendMessagePayload{
		ChatID:  chatID,
		BoardID: boardID,
		Message: message,
		Origin:  origin,
	}

	if isImage {
		payload.MessageMode = "agent"
		payload.Tools = map[string]interface{}{
			"image_generate": map[string]interface{}{
				"model":    model,
				"size":     nil,
				"style":    nil,
				"use_tool": "required",
			},
		}
		payload.AtReferences = []map[string]interface{}{
			{"type": "board", "id": boardID, "at_name": "Chaos", "from": "system"},
		}
	} else {
		payload.MessageMode = "ask"
		payload.ChatModel = model
		payload.Tools = map[string]interface{}{}
	}

	return payload
}
