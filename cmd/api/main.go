package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"gojet/internal/config"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		slog.Error("加载配置失败", "错误", err)
		os.Exit(1)
	}

	application, err := newApp(cfg)
	if err != nil {
		slog.Error("创建服务失败", "错误", err)
		os.Exit(1)
	}

	// 收到 SIGINT/SIGTERM 后取消 ctx，由 run 进入关闭流程，避免直接退出进程。
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err = application.run(ctx); err != nil {
		slog.Error("服务退出异常", "错误", err)
		os.Exit(1)
	}
}
