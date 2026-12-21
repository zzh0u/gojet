// Package lifecycle 按注册顺序启动组件，并按逆序关闭，供进程统一协调生命周期。
package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// Component 自行管理资源的启动和释放。
// Start 让组件进入可用状态；会阻塞运行的组件应在 Start 里拉起监听或循环后立即返回。
// 会等待的组件 Stop 应遵守 ctx 超时；只释放连接的组件可以忽略 ctx，并保证 Close 执行完。
type Component interface {
	Name() string
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// Manager 记录组件注册顺序：启动按登记顺序，关闭按逆序。
type Manager struct {
	components []Component
}

// New 创建空的生命周期管理器。
func New() *Manager {
	return &Manager{}
}

// Register 登记一个组件。先登记的先启动、后关闭。
func (m *Manager) Register(c Component) {
	if m == nil || c == nil {
		return
	}
	m.components = append(m.components, c)
}

// Start 按登记顺序启动全部组件。某个组件失败时逆序关闭已启动组件。
func (m *Manager) Start(ctx context.Context) error {
	if m == nil {
		return nil
	}

	for _, c := range m.components {
		slog.Info("正在启动组件", "组件", c.Name())
		if err := c.Start(ctx); err != nil {
			slog.Error("启动组件失败", "组件", c.Name(), "错误", err)
			if stopErr := m.Stop(ctx); stopErr != nil {
				slog.Error("启动失败后关闭组件出错", "错误", stopErr)
			}
			return fmt.Errorf("%s: %w", c.Name(), err)
		}
	}
	return nil
}

// Stop 按注册逆序关闭全部组件。单个组件失败时继续关闭其余组件。
// 超时由组件自己的 Stop 处理；管理器始终等待 Stop 返回，避免后续资源被跳过。
func (m *Manager) Stop(ctx context.Context) error {
	if m == nil {
		return nil
	}

	var errs []error
	for i := len(m.components) - 1; i >= 0; i-- {
		c := m.components[i]
		slog.Info("正在关闭组件", "组件", c.Name())
		if err := c.Stop(ctx); err != nil { // 等待该组件停完；失败也继续关后面的组件
			slog.Error("关闭组件失败", "组件", c.Name(), "错误", err)
			errs = append(errs, fmt.Errorf("%s: %w", c.Name(), err))
		}
	}
	return errors.Join(errs...)
}
