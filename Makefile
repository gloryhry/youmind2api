.PHONY: build run clean test docker-build docker-run

# 变量
BINARY_NAME=youmind2api
MAIN_PATH=./cmd/server

# 构建
build:
	go build -ldflags="-w -s" -o $(BINARY_NAME) $(MAIN_PATH)

# 运行（开发模式）
run:
	go run $(MAIN_PATH)

# 清理
clean:
	rm -f $(BINARY_NAME)
	go clean

# 测试
test:
	go test -v ./...

# 安装依赖
deps:
	go mod download
	go mod tidy

# Docker 构建
docker-build:
	docker build -t $(BINARY_NAME):latest .

# Docker 运行
docker-run:
	docker run -p 8080:8080 \
		-e YOUMIND_AUTH_COOKIE=$(YOUMIND_AUTH_COOKIE) \
		$(BINARY_NAME):latest

# 性能测试（需要安装 wrk）
bench:
	@echo "启动性能测试..."
	@echo "确保服务已启动在 localhost:8080"
	wrk -t12 -c400 -d30s http://localhost:8080/health

# 格式化代码
fmt:
	go fmt ./...

# 静态检查
lint:
	golangci-lint run

# 帮助
help:
	@echo "可用命令:"
	@echo "  make build        - 构建二进制文件"
	@echo "  make run          - 运行开发服务器"
	@echo "  make clean        - 清理构建文件"
	@echo "  make test         - 运行测试"
	@echo "  make deps         - 安装依赖"
	@echo "  make docker-build - 构建 Docker 镜像"
	@echo "  make docker-run   - 运行 Docker 容器"
	@echo "  make bench        - 性能测试"
	@echo "  make fmt          - 格式化代码"
	@echo "  make lint         - 静态检查"
