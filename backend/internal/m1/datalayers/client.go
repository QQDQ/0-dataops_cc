package datalayers

import (
	"context"
	"fmt"
	"time"

	"github.com/apache/arrow/go/v17/arrow"
	"github.com/apache/arrow/go/v17/arrow/flight"
	"github.com/apache/arrow/go/v17/arrow/flight/flightsql"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Client Datalayers Flight SQL 客户端
type Client struct {
	client  *flightsql.Client
	ctx     context.Context
	config  *config.DatalayersConfig
	valid   bool
	address string
}

// NewClient 创建新的 Datalayers 客户端
func NewClient(cfg *config.DatalayersConfig) (*Client, error) {
	if cfg == nil {
		return nil, fmt.Errorf("datalayers config is nil")
	}

	// 构建地址
	address := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)

	// 创建 gRPC 连接选项
	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}

	// 创建 Flight SQL 客户端
	client, err := flightsql.NewClient(address, nil, nil, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create flightsql client: %w", err)
	}

	// 认证
	ctx, err := client.Client.AuthenticateBasicToken(context.Background(), cfg.Username, cfg.Password)
	if err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to authenticate: %w", err)
	}

	c := &Client{
		client:  client,
		ctx:     ctx,
		config:  cfg,
		valid:   false,
		address: address,
	}

	// 初始化数据库和表
	if err := c.ensureDatabase(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to ensure database: %w", err)
	}

	if err := c.ensureTable(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to ensure table: %w", err)
	}

	if err := c.setTableTTL(); err != nil {
		logger.Warnf("Failed to set table TTL: %v", err)
		// TTL 设置失败不影响服务启动，只记录警告
	}

	// 设置数据库上下文
	c.useDatabase(cfg.Database)

	c.valid = true
	logger.Infof("Datalayers client initialized: database=%s, table=%s, ttl=%s", cfg.Database, cfg.Table, cfg.TTL)

	return c, nil
}

// ensureDatabase 确保数据库存在
func (c *Client) ensureDatabase() error {
	sql := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s", c.config.Database)
	_, err := c.execute(sql)
	if err != nil {
		return fmt.Errorf("failed to create database: %w", err)
	}
	logger.Infof("Database ensured: %s", c.config.Database)
	return nil
}

// ensureTable 确保表存在（v2.0：支持 UNS 架构）
func (c *Client) ensureTable() error {
	sql := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s.%s (
		time TIMESTAMP(3) NOT NULL,
		asset_id STRING NOT NULL,
		metric_path STRING NOT NULL,
		point_name STRING NOT NULL,
		point_type STRING NOT NULL,
		data_type INT8 NOT NULL,
		bool_val BOOLEAN,
		float_val DOUBLE,
		int_val INT64,
		string_val STRING,
		timestamp key(time)
	)
	PARTITION BY HASH(asset_id, metric_path, point_name, point_type, data_type) PARTITIONS 8
	ENGINE=TimeSeries
	WITH (ttl='%s')`, c.config.Database, c.config.Table, c.config.TTL)

	_, err := c.execute(sql)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	logger.Infof("Table ensured: %s.%s (v2.0 UNS schema)", c.config.Database, c.config.Table)
	return nil
}

// setTableTTL 设置表的 TTL（如果表已存在，更新 TTL）
func (c *Client) setTableTTL() error {
	sql := fmt.Sprintf("ALTER TABLE %s.%s MODIFY OPTIONS ttl='%s';", c.config.Database, c.config.Table, c.config.TTL)
	_, err := c.execute(sql)
	if err != nil {
		// 如果表不存在或 TTL 设置失败，记录警告但不返回错误
		// 因为表可能刚创建，TTL 已经在 CREATE TABLE 中设置了
		return fmt.Errorf("failed to set TTL (this is OK if table was just created): %w", err)
	}
	logger.Infof("Table TTL updated: %s.%s, ttl=%s", c.config.Database, c.config.Table, c.config.TTL)
	return nil
}

// useDatabase 设置数据库上下文
func (c *Client) useDatabase(database string) {
	c.ctx = metadata.AppendToOutgoingContext(c.ctx, "database", database)
}

// timeoutContext 创建带超时的上下文
func (c *Client) timeoutContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	ctx = metadata.NewOutgoingContext(ctx, metadata.MD{})

	if md, ok := metadata.FromOutgoingContext(c.ctx); ok {
		ctx = metadata.NewOutgoingContext(ctx, md)
	}
	return ctx, cancel
}

// execute 执行 SQL 语句
func (c *Client) execute(sql string) ([]arrow.Record, error) {
	ctx, cancel := c.timeoutContext()
	defer cancel()

	flightInfo, err := c.client.Execute(ctx, sql)
	if err != nil {
		logger.Errorf("Failed to execute SQL: %s, error: %v", sql, err)
		if grpcErr, ok := err.(interface{ GRPCStatus() *status.Status }); ok {
			status := grpcErr.GRPCStatus()
			errorMsg := status.Message()
			c.valid = false
			return nil, fmt.Errorf("%s", errorMsg)
		}
		c.valid = false
		return nil, err
	}

	c.valid = true
	return c.doGet(flightInfo.GetEndpoint()[0].GetTicket())
}

// doGet 获取查询结果
func (c *Client) doGet(ticket *flight.Ticket) ([]arrow.Record, error) {
	ctx, cancel := c.timeoutContext()
	defer cancel()

	reader, err := c.client.DoGet(ctx, ticket)
	if err != nil {
		return nil, err
	}
	defer reader.Release()

	var records []arrow.Record
	for reader.Next() {
		record := reader.Record()
		record.Retain()
		records = append(records, record)
	}

	return records, nil
}

// IsValid 检查客户端是否有效
func (c *Client) IsValid() bool {
	return c.valid
}

// Close 关闭客户端
func (c *Client) Close() error {
	if c.client != nil {
		c.valid = false
		return c.client.Close()
	}
	return nil
}

// HealthCheck 健康检查（执行简单查询）
func (c *Client) HealthCheck() error {
	_, err := c.execute("SELECT 1")
	return err
}

// ExecuteSQL 执行 SQL 语句（公开方法，供 BatchWriter 使用）
func (c *Client) ExecuteSQL(sql string) ([]arrow.Record, error) {
	return c.execute(sql)
}

// GetDatabase 获取数据库名
func (c *Client) GetDatabase() string {
	return c.config.Database
}

// GetTable 获取表名
func (c *Client) GetTable() string {
	return c.config.Table
}

