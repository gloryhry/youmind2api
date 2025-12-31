package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config 应用配置
type Config struct {
	// 服务器配置
	Host string // 监听地址
	Port string // 监听端口

	// 认证配置
	AuthCookie string // YouMind 认证 Cookie

	// 并发配置
	MaxConnections  int // 最大并发连接数
	MaxConnsPerHost int // 每个主机最大连接数

	// 超时配置（秒）
	ReadTimeout  int // 读取超时
	WriteTimeout int // 写入超时
	IdleTimeout  int // 空闲超时

	// 日志配置
	LogLevel string // 日志级别: debug, info, warn, error
	LogJSON  bool   // 是否使用 JSON 格式日志

	// 功能配置
	EnableHealthCheck bool // 启用健康检查端点
	EnableCORS        bool // 启用 CORS
}

// Load 从环境变量加载配置
func Load() *Config {
	return &Config{
		// 服务器配置
		Host: getEnv("HOST", "0.0.0.0"),
		Port: getEnv("PORT", "8080"),

		// 认证配置
		AuthCookie: getEnv("YOUMIND_AUTH_COOKIE", ""),

		// 并发配置
		MaxConnections:  getEnvInt("MAX_CONNECTIONS", 10000),
		MaxConnsPerHost: getEnvInt("MAX_CONNS_PER_HOST", 512),

		// 超时配置
		ReadTimeout:  getEnvInt("READ_TIMEOUT", 30),
		WriteTimeout: getEnvInt("WRITE_TIMEOUT", 300),
		IdleTimeout:  getEnvInt("IDLE_TIMEOUT", 120),

		// 日志配置
		LogLevel: getEnv("LOG_LEVEL", "info"),
		LogJSON:  getEnvBool("LOG_JSON", false),

		// 功能配置
		EnableHealthCheck: getEnvBool("ENABLE_HEALTH_CHECK", true),
		EnableCORS:        getEnvBool("ENABLE_CORS", true),
	}
}

// Address 返回完整监听地址
func (c *Config) Address() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

// Print 打印配置信息（隐藏敏感信息）
func (c *Config) Print() {
	fmt.Println("─────────────────────────────────────")
	fmt.Println("📋 当前配置:")
	fmt.Printf("   HOST              = %s\n", c.Host)
	fmt.Printf("   PORT              = %s\n", c.Port)
	fmt.Printf("   AUTH_COOKIE       = %s\n", maskString(c.AuthCookie))
	fmt.Printf("   MAX_CONNECTIONS   = %d\n", c.MaxConnections)
	fmt.Printf("   MAX_CONNS_PER_HOST= %d\n", c.MaxConnsPerHost)
	fmt.Printf("   READ_TIMEOUT      = %ds\n", c.ReadTimeout)
	fmt.Printf("   WRITE_TIMEOUT     = %ds\n", c.WriteTimeout)
	fmt.Printf("   IDLE_TIMEOUT      = %ds\n", c.IdleTimeout)
	fmt.Printf("   LOG_LEVEL         = %s\n", c.LogLevel)
	fmt.Printf("   ENABLE_CORS       = %v\n", c.EnableCORS)
	fmt.Println("─────────────────────────────────────")
}

// maskString 掩码敏感字符串
func maskString(s string) string {
	if s == "" {
		return "(未设置)"
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "****" + s[len(s)-4:]
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		value = strings.ToLower(value)
		return value == "true" || value == "1" || value == "yes"
	}
	return defaultValue
}
