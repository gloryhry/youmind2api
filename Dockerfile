# 构建阶段
FROM golang:1.21-alpine AS builder

WORKDIR /app

# 安装依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 构建二进制
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o youmind2api ./cmd/server

# 运行阶段
FROM alpine:3.18

WORKDIR /app

# 安装 ca-certificates（用于 HTTPS 请求）
RUN apk --no-cache add ca-certificates

# 从构建阶段复制二进制
COPY --from=builder /app/youmind2api .

# 暴露端口
EXPOSE 8080

# 运行
CMD ["./youmind2api"]
