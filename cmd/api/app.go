package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gojet/internal/auth"
	"gojet/internal/config"
	"gojet/internal/health"
	"gojet/internal/infra/httpserver"
	"gojet/internal/infra/lifecycle"
	"gojet/internal/infra/logger"
	"gojet/internal/infra/middleware"
	"gojet/internal/infra/postgres"
	"gojet/internal/infra/redis"
	"gojet/internal/user"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const defaultShutdownTimeout = 10 * time.Second

// app 保存进程级依赖。
type app struct {
	config    *config.Config
	http      *httpserver.Server
	lifecycle *lifecycle.Manager
}

func newApp(cfg *config.Config) (*app, error) {
	if err := logger.Init(cfg.Logging.Level, cfg.Logging.Output, cfg.Logging.FilePath); err != nil {
		return nil, err
	}

	gin.SetMode(cfg.App.Mode)

	lifecycleManager := lifecycle.New()
	pg := postgres.New(cfg.Database.GetDSN())
	if err := pg.Start(context.Background()); err != nil {
		return nil, err
	}
	lifecycleManager.Register(pg) // 先登记底层资源，关闭时最后释放

	if err := user.AutoMigrate(pg.DB()); err != nil {
		return nil, cleanupInit(lifecycleManager, cfg, fmt.Errorf("数据库迁移失败: %w", err))
	}

	rd := redis.New(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
	if err := rd.Start(context.Background()); err != nil {
		return nil, cleanupInit(lifecycleManager, cfg, fmt.Errorf("连接 Redis 失败: %w", err))
	}
	slog.Info("Redis 连接成功")
	lifecycleManager.Register(rd)

	userRepo := user.NewUserRepository(pg.DB(), rd.Raw())
	slog.Info("用户缓存已启用")

	userSvc := user.New(userRepo)
	slog.Info("正在初始化应用示例数据")
	if err := userSvc.CreateInitialData(); err != nil {
		return nil, cleanupInit(lifecycleManager, cfg, fmt.Errorf("初始化示例数据失败: %w", err))
	}

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.Logging(slog.Default()))
	registerHTTPRoutes(
		engine,
		cfg.JWT.Secret,
		health.New(dbConn(pg.DB()), cfg.App.Version),
		auth.NewHandler(auth.New(userRepo, cfg)),
		user.NewHandler(userSvc),
	)

	httpServer := httpserver.New(cfg.App.Port, engine)
	lifecycleManager.Register(httpServer) // HTTP 依赖 Redis/PostgreSQL，关闭时最先停止

	return &app{
		config:    cfg,
		http:      httpServer,
		lifecycle: lifecycleManager,
	}, nil
}

func (a *app) run(ctx context.Context) error {
	if err := a.lifecycle.Start(ctx); err != nil { // 启动尚未运行的组件，当前主要是 HTTP 监听
		return err // Start 失败时管理器已经逆序关闭已启动组件
	}

	select {
	case err := <-a.http.Err():
		stopErr := a.stop() // 监听意外结束时仍释放 Redis / PostgreSQL
		if err != nil {
			return err
		}
		return stopErr
	case <-ctx.Done():
		slog.Info("收到退出信号，开始关闭")
		if err := a.stop(); err != nil {
			serveErr := <-a.http.Err()
			if serveErr != nil {
				return errors.Join(err, serveErr)
			}
			return err
		}
		return <-a.http.Err() // 等 Serve 返回，确认 HTTP 已停止
	}
}

func (a *app) stop() error {
	slog.Info("服务器正在关闭...")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout(a.config)) // 整段关闭共用这一次超时
	defer cancel()

	if a.lifecycle == nil {
		return nil
	}
	return a.lifecycle.Stop(ctx)
}

// cleanupInit 在初始化失败时关闭已经登记成功的组件，再把原始错误返回给调用方。
func cleanupInit(lifecycleManager *lifecycle.Manager, cfg *config.Config, cause error) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout(cfg))
	defer cancel()
	if stopErr := lifecycleManager.Stop(ctx); stopErr != nil {
		slog.Error("初始化失败后清理资源出错", "错误", stopErr)
	}
	return cause
}

func shutdownTimeout(cfg *config.Config) time.Duration {
	if cfg == nil || cfg.App.ShutdownTimeoutSeconds <= 0 {
		return defaultShutdownTimeout
	}
	return time.Duration(cfg.App.ShutdownTimeoutSeconds) * time.Second
}

// registerHTTPRoutes 挂载公开路由和需要登录的路由。
func registerHTTPRoutes(engine *gin.Engine, secret string, healthHandler *health.Handler, authHandler *auth.Handler, userHandler *user.Handler) {
	healthHandler.RegisterRoutes(engine)
	authHandler.RegisterRoutes(engine)

	protected := engine.Group("")
	protected.Use(middleware.JWT(secret)) // 仅受保护分组校验 JWT
	userHandler.RegisterRoutes(protected)
}

func dbConn(db *gorm.DB) *sql.DB {
	conn, err := db.DB()
	if err != nil {
		slog.Error("获取数据库连接失败", "错误", err)
		return nil
	}
	return conn
}
