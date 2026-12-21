// Package postgres PostgreSQL 客户端。可复用，不依赖具体业务模块。
package postgres

import (
	"context"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Client 管理 PostgreSQL 连接池的启动和关闭。
type Client struct {
	dsn string
	db  *gorm.DB
}

// New 保存 DSN，真正连接发生在 Start。
func New(dsn string) *Client {
	return &Client{dsn: dsn}
}

// Name 返回生命周期组件名。
func (c *Client) Name() string { return "postgres" }

// Start 打开连接池。重复调用时如果已经连接则直接返回。
func (c *Client) Start(context.Context) error {
	if c.db != nil {
		return nil
	}
	db, err := Open(c.dsn)
	if err != nil {
		return err
	}
	c.db = db
	return nil
}

// Stop 关闭连接池。忽略超时 ctx，保证 Close 执行完。
func (c *Client) Stop(context.Context) error {
	return Close(c.db)
}

// DB 返回已连接的 GORM 实例，供迁移和仓储使用。
func (c *Client) DB() *gorm.DB {
	return c.db
}

// Close 关闭底层连接池。
func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	conn, err := db.DB()
	if err != nil {
		return err
	}
	return conn.Close()
}

// Open 使用 DSN 连接 PostgreSQL。
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}
	return db, nil
}
