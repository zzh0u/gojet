// Package redis Redis 客户端封装。可复用，不依赖具体业务模块。
package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// Client Redis 客户端封装。
type Client struct {
	host     string
	port     int
	password string
	db       int
	client   *goredis.Client
}

// New 保存连接参数，真正连接发生在 Start。
func New(host string, port int, password string, db int) *Client {
	return &Client{
		host:     host,
		port:     port,
		password: password,
		db:       db,
	}
}

// NewClient 创建并探测 Redis 连接。
func NewClient(host string, port int, password string, db int) (*Client, error) {
	client := New(host, port, password, db)
	if err := client.Start(context.Background()); err != nil {
		return nil, err
	}
	return client, nil
}

// Name 返回生命周期组件名。
func (c *Client) Name() string { return "redis" }

// Start 创建并探测 Redis 连接。重复调用时如果已经连接则直接返回。
func (c *Client) Start(context.Context) error {
	if c.client != nil {
		return nil
	}

	client := goredis.NewClient(&goredis.Options{
		Addr:     fmt.Sprintf("%s:%d", c.host, c.port),
		Password: c.password,
		DB:       c.db,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		return fmt.Errorf("连接 Redis 失败: %w", err)
	}

	c.client = client
	return nil
}

// Raw 返回原始 redis 客户端，供仓储层读写缓存。
func (c *Client) Raw() *goredis.Client {
	return c.client
}

// Stop 关闭连接。忽略超时 ctx，保证 Close 执行完。
func (c *Client) Stop(context.Context) error {
	return c.Close()
}

// Close 关闭连接。
func (c *Client) Close() error {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Close()
}
