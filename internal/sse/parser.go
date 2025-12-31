package sse

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"youmind2api/internal/models"
)

// Parser SSE 解析器
type Parser struct {
	reader *bufio.Reader
}

// NewParser 创建新的 SSE 解析器
func NewParser(body []byte) *Parser {
	return &Parser{
		reader: bufio.NewReader(bytes.NewReader(body)),
	}
}

// NewParserFromReader 从 Reader 创建 SSE 解析器
func NewParserFromReader(r io.Reader) *Parser {
	return &Parser{
		reader: bufio.NewReader(r),
	}
}

// Event SSE 事件
type Event struct {
	Mode       string                 `json:"mode,omitempty"`
	DataType   string                 `json:"dataType,omitempty"`
	Data       interface{}            `json:"data,omitempty"`
	Path       string                 `json:"path,omitempty"`
	TargetID   string                 `json:"targetId,omitempty"`
	TargetType string                 `json:"targetType,omitempty"`
	Event      string                 `json:"event,omitempty"`
}

// ParseAll 解析所有 SSE 事件
func (p *Parser) ParseAll() ([]Event, error) {
	var events []Event
	for {
		event, err := p.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return events, err
		}
		if event != nil {
			events = append(events, *event)
		}
	}
	return events, nil
}

// Next 获取下一个 SSE 事件
func (p *Parser) Next() (*Event, error) {
	for {
		line, err := p.reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data := strings.TrimPrefix(line, "data: ")
		if data == "[DONE]" || data == "" {
			continue
		}

		var event Event
		if err := json.Unmarshal([]byte(data), &event); err != nil {
			continue
		}

		// 跳过无用事件
		if event.Event == "keepalive" || event.Event == "error" || event.Event == "sync_credit_account" {
			continue
		}

		return &event, nil
	}
}

// ConvertToOpenAI 将 YouMind 事件转换为 OpenAI 格式
func ConvertToOpenAI(event *Event, isStream bool) *models.ChatCompletionResponse {
	now := time.Now().Unix()
	objType := "chat.completion"
	if isStream {
		objType = "chat.completion.chunk"
	}

	// 处理文本追加
	if event.Mode == "append_string" && event.TargetType == "CompletionBlock" && event.Path == "data" {
		content, ok := event.Data.(string)
		if !ok {
			return nil
		}
		return &models.ChatCompletionResponse{
			ID:      event.TargetID,
			Object:  objType,
			Created: now,
			Model:   "youmind",
			Choices: []models.ChatCompletionChoice{{
				Index: 0,
				Delta: &models.ChatDelta{Content: content},
			}},
		}
	}

	// 处理图像生成结果
	if event.Mode == "replace" && event.Path == "tool_result" {
		dataMap, ok := event.Data.(map[string]interface{})
		if !ok {
			return nil
		}
		imageURLs, ok := dataMap["image_urls"].([]interface{})
		if !ok || len(imageURLs) == 0 {
			return nil
		}
		imageURL, ok := imageURLs[0].(string)
		if !ok {
			return nil
		}
		return &models.ChatCompletionResponse{
			ID:      event.TargetID,
			Object:  objType,
			Created: now,
			Model:   "youmind",
			Choices: []models.ChatCompletionChoice{{
				Index: 0,
				Delta: &models.ChatDelta{Content: fmt.Sprintf("\n\n![Generated Image](%s)", imageURL)},
			}},
		}
	}

	// 处理完成状态
	if event.Mode == "replace" && event.TargetType == "Message" && event.Path == "status" {
		if event.Data == "success" {
			finishReason := "stop"
			return &models.ChatCompletionResponse{
				ID:      event.TargetID,
				Object:  objType,
				Created: now,
				Model:   "youmind",
				Choices: []models.ChatCompletionChoice{{
					Index:        0,
					Delta:        &models.ChatDelta{},
					FinishReason: &finishReason,
				}},
			}
		}
	}

	return nil
}

// CollectFullResponse 收集完整响应内容
func CollectFullResponse(events []Event) (content string, imageURL string, messageID string) {
	for _, event := range events {
		// 收集文本内容
		if event.Mode == "append_string" && event.TargetType == "CompletionBlock" && event.Path == "data" {
			if text, ok := event.Data.(string); ok {
				content += text
			}
		}

		// 收集图像 URL
		if event.Mode == "replace" && event.Path == "tool_result" {
			if dataMap, ok := event.Data.(map[string]interface{}); ok {
				if urls, ok := dataMap["image_urls"].([]interface{}); ok && len(urls) > 0 {
					if url, ok := urls[0].(string); ok {
						imageURL = url
					}
				}
			}
		}

		// 收集消息 ID
		if event.DataType == "Message" {
			if dataMap, ok := event.Data.(map[string]interface{}); ok {
				if id, ok := dataMap["id"].(string); ok {
					messageID = id
				}
			}
		}
	}
	return
}

// CollectGeminiResponse 收集完整响应并转换为 Gemini 格式
func CollectGeminiResponse(events []Event, promptLen int) *models.GeminiResponse {
	content, imageURL, _ := CollectFullResponse(events)

	var parts []models.GeminiPart

	// 添加文本部分
	if content != "" {
		parts = append(parts, models.GeminiPart{Text: content})
	}

	// 添加图片部分（使用 file_data 格式，因为 YouMind 返回的是 URL）
	if imageURL != "" {
		parts = append(parts, models.GeminiPart{
			FileData: &models.GeminiFileData{
				MimeType: "image/png",
				FileUri:  imageURL,
			},
		})
	}

	// 如果没有任何内容，添加空文本
	if len(parts) == 0 {
		parts = append(parts, models.GeminiPart{Text: ""})
	}

	contentLen := len(content)

	return &models.GeminiResponse{
		Candidates: []models.GeminiCandidate{{
			Content: models.GeminiContent{
				Role:  "model",
				Parts: parts,
			},
			FinishReason: "STOP",
			Index:        0,
		}},
		UsageMetadata: &models.GeminiUsage{
			PromptTokenCount:     promptLen,
			CandidatesTokenCount: contentLen,
			TotalTokenCount:      promptLen + contentLen,
		},
	}
}

// ConvertToGeminiStream 将 YouMind 事件转换为 Gemini 流式格式
func ConvertToGeminiStream(event *Event) *models.GeminiResponse {
	// 处理文本追加
	if event.Mode == "append_string" && event.TargetType == "CompletionBlock" && event.Path == "data" {
		content, ok := event.Data.(string)
		if !ok {
			return nil
		}
		return &models.GeminiResponse{
			Candidates: []models.GeminiCandidate{{
				Content: models.GeminiContent{
					Role:  "model",
					Parts: []models.GeminiPart{{Text: content}},
				},
				Index: 0,
			}},
		}
	}

	// 处理图像生成结果
	if event.Mode == "replace" && event.Path == "tool_result" {
		dataMap, ok := event.Data.(map[string]interface{})
		if !ok {
			return nil
		}
		imageURLs, ok := dataMap["image_urls"].([]interface{})
		if !ok || len(imageURLs) == 0 {
			return nil
		}
		imageURL, ok := imageURLs[0].(string)
		if !ok {
			return nil
		}
		return &models.GeminiResponse{
			Candidates: []models.GeminiCandidate{{
				Content: models.GeminiContent{
					Role: "model",
					Parts: []models.GeminiPart{{
						FileData: &models.GeminiFileData{
							MimeType: "image/png",
							FileUri:  imageURL,
						},
					}},
				},
				Index: 0,
			}},
		}
	}

	// 处理完成状态
	if event.Mode == "replace" && event.TargetType == "Message" && event.Path == "status" {
		if event.Data == "success" {
			return &models.GeminiResponse{
				Candidates: []models.GeminiCandidate{{
					Content: models.GeminiContent{
						Role:  "model",
						Parts: []models.GeminiPart{{Text: ""}},
					},
					FinishReason: "STOP",
					Index:        0,
				}},
			}
		}
	}

	return nil
}

