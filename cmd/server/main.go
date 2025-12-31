package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/valyala/fasthttp"
	"youmind2api/internal/config"
	"youmind2api/internal/handler"
)

func main() {
	// 设置最大 CPU 核心使用
	runtime.GOMAXPROCS(runtime.NumCPU())

	// 加载配置
	cfg := config.Load()

	// 打印启动信息
	log.Println("🚀 YouMind2API 服务器启动")
	log.Printf("📍 监听地址: %s", cfg.Address())
	log.Printf("⚡ 最大并发连接: %d", cfg.MaxConnections)
	log.Printf("🔧 CPU 核心数: %d", runtime.NumCPU())

	// 打印配置
	cfg.Print()

	// 打印 API 端点
	fmt.Println("📚 API 端点:")
	fmt.Println("   GET  /v1/models           - 获取模型列表")
	fmt.Println("   GET  /v1/models/{id}      - 获取特定模型")
	fmt.Println("   POST /v1/chat/completions - 聊天完成")
	if cfg.EnableHealthCheck {
		fmt.Println("   GET  /health              - 健康检查")
	}
	fmt.Println("─────────────────────────────────────")

	// 创建处理器
	h := handler.NewHandler(cfg)

	// 创建服务器
	server := &fasthttp.Server{
		Handler:            h.HandleRequest,
		Name:               "YouMind2API",
		MaxConnsPerIP:      cfg.MaxConnections,
		MaxRequestsPerConn: 0, // 无限制
		ReadBufferSize:     16 * 1024,
		WriteBufferSize:    16 * 1024,
		Concurrency:        cfg.MaxConnections,
		DisableKeepalive:   false,
		TCPKeepalive:       true,
		ReduceMemoryUsage:  false,
	}

	// 优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		log.Println("🛑 正在关闭服务器...")
		if err := server.Shutdown(); err != nil {
			log.Printf("❌ 关闭服务器错误: %v", err)
		}
	}()

	// 启动服务器
	if err := server.ListenAndServe(cfg.Address()); err != nil {
		log.Fatalf("❌ 服务器启动失败: %v", err)
	}
}
