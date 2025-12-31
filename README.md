# YouMind2API (Go Version)

YouMind API 转 OpenAI API 格式的高性能代理服务器。

## 特性

- ⚡ **高性能**: 使用 fasthttp 替代标准库，支持高并发
- 🔄 **OpenAI 兼容**: 完全兼容 OpenAI Chat Completions API
- 🖼️ **图像生成**: 支持多种图像生成模型
- 🌊 **流式响应**: 支持 SSE 流式传输
- 🐳 **容器化**: 提供 Docker 支持

## 支持的模型

### 对话模型
- GPT-4o, GPT-4o-mini, GPT-4.1, GPT-5-mini, GPT-5-nano
- Claude 3.5 Haiku, Claude 3.7 Sonnet, Claude 4 Sonnet, Claude 4.5 Sonnet
- Gemini 2.5 Pro, Gemini 2.5 Flash
- DeepSeek R1, Grok 4 Fast
- Kimi K2, MiniMax M2, Qwen Turbo

### 图像生成模型
- GPT Image 1
- Gemini 2.5 Flash Image Preview
- Gemini 3 Pro Image Preview
- JiMeng 4.0

## 快速开始

### 本地运行

```bash
# 安装依赖
make deps

# 运行
YOUMIND_AUTH_COOKIE=your_cookie make run
```

### Docker 运行

```bash
# 构建镜像
make docker-build

# 运行容器
YOUMIND_AUTH_COOKIE=your_cookie make docker-run
```

## 配置

通过环境变量配置（参见 `.env.example`）：

### 服务器配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `HOST` | 0.0.0.0 | 监听地址 |
| `PORT` | 8080 | 监听端口 |

### 认证配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `YOUMIND_AUTH_COOKIE` | - | YouMind 认证 Cookie（必填） |

### 并发配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `MAX_CONNECTIONS` | 10000 | 最大并发连接数 |
| `MAX_CONNS_PER_HOST` | 512 | 每个主机最大连接数 |

### 超时配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `READ_TIMEOUT` | 30 | 读取超时（秒） |
| `WRITE_TIMEOUT` | 300 | 写入超时（秒） |
| `IDLE_TIMEOUT` | 120 | 空闲超时（秒） |

### 日志配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `LOG_LEVEL` | info | 日志级别: debug, info, warn, error |
| `LOG_JSON` | false | 是否使用 JSON 格式日志 |

### 功能配置

| 变量 | 默认值 | 说明 |
|------|--------|------|
| `ENABLE_HEALTH_CHECK` | true | 启用健康检查端点 /health |
| `ENABLE_CORS` | true | 启用 CORS 跨域支持 |

## API 端点

### 获取模型列表
```
GET /v1/models
```

### 获取特定模型
```
GET /v1/models/{model_id}
```

### 聊天完成
```
POST /v1/chat/completions
```

请求体：
```json
{
  "model": "gpt-4o",
  "messages": [
    {"role": "user", "content": "Hello!"}
  ],
  "stream": false
}
```

### 健康检查
```
GET /health
```

### Gemini API 兼容端点

#### 内容生成（非流式）
```
POST /v1beta/models/{model}:generateContent
```

请求体：
```json
{
  "contents": [
    {
      "parts": [
        { "text": "Hello!" }
      ]
    }
  ]
}
```

#### 内容生成（流式）
```
POST /v1beta/models/{model}:streamGenerateContent?alt=sse
```

#### 图片生成
```
POST /v1beta/models/gemini-2.5-flash-image-preview:generateContent
```

请求体：
```json
{
  "contents": [
    {
      "parts": [
        { "text": "Generate an image of a sunset" }
      ]
    }
  ],
  "generationConfig": {
    "responseModalities": ["TEXT", "IMAGE"]
  }
}
```

> **注意**：
> - Gemini API 认证使用 `x-goog-api-key` 头，传入 YouMind 认证 Cookie
> - 图片生成响应使用 `file_data` 格式（包含 `file_uri`）返回图片 URL


## 使用示例

```bash
# 非流式请求
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_COOKIE" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'

# 流式请求
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_COOKIE" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Hello!"}],
    "stream": true
  }'
```

## 性能优化

Go 版本相比 Deno 版本的优势：

1. **连接池复用**: 使用 fasthttp 的连接池，减少连接建立开销
2. **内存优化**: 对象池复用，减少 GC 压力
3. **并发模型**: 利用 goroutine 轻量级并发
4. **零拷贝**: fasthttp 优化的字节处理

## 注意事项

- 不支持多轮对话（每次请求只使用最后一条消息）
- 部分图像模型有使用限制（如 gemini-3-pro-image 每天只有两次）
- 需要使用邮箱登录 YouMind，不要用 Google 登录
