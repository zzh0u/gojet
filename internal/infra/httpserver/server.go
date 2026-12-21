// Package httpserver 管理 HTTP 服务的监听、运行和优雅关闭。
package httpserver

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strconv"
)

// Server 管理 HTTP 服务生命周期。
type Server struct {
	server   *http.Server
	port     int
	serveErr chan error
}

// New 使用端口和已组装好的 Handler 创建 HTTP 服务。真正监听发生在 Start。
func New(port int, handler http.Handler) *Server {
	return &Server{
		port: port,
		server: &http.Server{
			Addr:    ":" + strconv.Itoa(port),
			Handler: handler,
		},
	}
}

// Name 返回生命周期组件名。
func (s *Server) Name() string { return "http" }

// Start 开始监听，并在后台提供服务。监听成功后立即返回。
func (s *Server) Start(context.Context) error {
	if s.serveErr != nil {
		return nil
	}

	slog.Info("服务器启动中", "端口", s.port)
	ln, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return err
	}

	s.serveErr = make(chan error, 1)
	go func() {
		serveErr := s.server.Serve(ln)
		if errors.Is(serveErr, http.ErrServerClosed) {
			serveErr = nil // Shutdown 后的正常返回
		}
		s.serveErr <- serveErr
	}()
	return nil
}

// Stop 停止接收新请求，并等待正在处理的请求结束。
func (s *Server) Stop(ctx context.Context) error {
	if s == nil || s.server == nil {
		return nil
	}

	err := s.server.Shutdown(ctx)
	if err == nil {
		return nil
	}

	_ = s.server.Close() // 超时后强制断开剩余连接，再把原错误交回上层记录
	return err
}

// Err 返回 Serve 结束通道，供应用等待监听退出。
func (s *Server) Err() <-chan error {
	return s.serveErr
}
