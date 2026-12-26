package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GontIhc/echobox/backend/internal/httpapi"
	"github.com/GontIhc/echobox/backend/internal/store"
)

// buildVersion is overridden at release build time via -ldflags "-X main.buildVersion=<version>".
var buildVersion = "0.1.0-dev"

func main() {
	// 从环境变量读取监听地址、版本号与 SQLite 数据库路径，未设置时使用默认值
	addr := envOrDefault("ECHOBOX_ADDR", ":8080")
	version := envOrDefault("ECHOBOX_VERSION", buildVersion)
	dbPath := envOrDefault("ECHOBOX_DB_PATH", "echobox.db")

	noteStore, err := store.OpenSQLite(dbPath, nil)
	if err != nil {
		log.Fatalf("open sqlite store (%s): %v", dbPath, err)
	}
	defer func() {
		if err := noteStore.Close(); err != nil {
			log.Printf("close sqlite store failed: %v", err)
		}
	}()

	// 构建 HTTP 路由处理器（注入当前版本号与笔记存储）
	handler := httpapi.NewHandler(httpapi.Config{
		Version: version,
		Notes:   noteStore,
	})

	// 配置 HTTP 服务器；ReadHeaderTimeout 可防止慢速请求头攻击（Slowloris）
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 在后台 goroutine 启动服务，并通过带缓冲的 channel 接收启动/运行期异常
	errCh := make(chan error, 1)
	go func() {
		log.Printf("echobox-server listening on %s (version=%s)", addr, version)
		// http.ErrServerClosed 是调用 Shutdown() 正常退出时返回的哨兵错误，不应视为异常
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	// 监听系统中断信号（Ctrl+C 的 SIGINT 或容器停止时的 SIGTERM）
	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// 阻塞等待：要么服务异常退出，要么收到系统停止信号后执行优雅关闭
	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("server error: %v", err)
		}
	case <-sigCtx.Done():
		log.Printf("shutting down echobox-server...")
		// 最多给正在处理的请求 5 秒钟完成收尾，超时则强制退出
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}
}

// envOrDefault 读取环境变量，若为空则返回回退默认值。
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
