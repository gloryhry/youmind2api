package models

// YouMindBoardsResponse Board 列表响应
type YouMindBoard struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// YouMindChatResponse 创建聊天响应
type YouMindChatResponse struct {
	ID string `json:"id"`
}

// YouMindSendMessagePayload 发送消息请求体
type YouMindSendMessagePayload struct {
	ChatID      string                 `json:"chat_id"`
	BoardID     string                 `json:"board_id"`
	Message     string                 `json:"message"`
	Origin      map[string]interface{} `json:"origin"`
	MessageMode string                 `json:"message_mode"`
	ChatModel   string                 `json:"chat_model,omitempty"`
	Tools       map[string]interface{} `json:"tools"`
	AtReferences []map[string]interface{} `json:"at_references,omitempty"`
}

// YouMindSSEEvent SSE 事件
type YouMindSSEEvent struct {
	Event      string                 `json:"event,omitempty"`
	Mode       string                 `json:"mode,omitempty"`
	DataType   string                 `json:"dataType,omitempty"`
	Data       interface{}            `json:"data,omitempty"`
	Path       string                 `json:"path,omitempty"`
	TargetID   string                 `json:"targetId,omitempty"`
	TargetType string                 `json:"targetType,omitempty"`
}

// ImageToolResult 图像工具结果
type ImageToolResult struct {
	ImageURLs []string `json:"image_urls"`
}
