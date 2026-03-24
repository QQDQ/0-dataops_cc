package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

var globalConfig *Config

// Config 全局配置
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Datalayers DatalayersConfig `yaml:"datalayers"`
	Log        LogConfig         `yaml:"log"`
	JWT        JWTConfig         `yaml:"jwt"`
	Services   ServicesConfig   `yaml:"services"`
	Security   SecurityConfig   `yaml:"security"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port        int    `yaml:"port"`
	Host        string `yaml:"host"`
	Mode        string `yaml:"mode"` // debug, release, test
	DisableAuth bool   `yaml:"disableAuth"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	DBName       string `yaml:"dbname"`
	SSLMode      string `yaml:"sslmode"`
	MaxOpenConns int    `yaml:"maxOpenConns"`
	MaxIdleConns int    `yaml:"maxIdleConns"`
}

// DatalayersConfig Datalayers 配置
type DatalayersConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Database string `yaml:"database"` // 数据库名
	Table    string `yaml:"table"`   // 表名
	TTL      string `yaml:"ttl"`     // 数据保留时间，如 "90d", "30d", "1y"
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `yaml:"level"`      // trace, debug, info, warn, error, fatal
	Output     string `yaml:"output"`     // console, file
	File       string `yaml:"file"`       // 日志文件路径
	MaxSize    int    `yaml:"maxSize"`    // MB
	MaxBackups int    `yaml:"maxBackups"` // 保留文件数
	MaxAge     int    `yaml:"maxAge"`     // 保留天数
	Compress   bool   `yaml:"compress"`   // 是否压缩
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret     string `yaml:"secret"`
	Expiration string `yaml:"expiration"` // 如: 24h, 7d
}

// ServicesConfig 服务配置（用于 Gateway）
type ServicesConfig struct {
	M1Service string `yaml:"m1Service"` // gRPC 地址
	M3Service string `yaml:"m3Service"`
	M4Service string `yaml:"m4Service"`
	M5Service string `yaml:"m5Service"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
	EncryptionKey string `yaml:"encryptionKey"` // AES 加密密钥（32字节，Base64编码）
}

// Load 加载配置文件
func Load(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	config := &Config{}
	if err := yaml.Unmarshal(data, config); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	globalConfig = config
	return nil
}

// Get 获取全局配置
func Get() *Config {
	if globalConfig == nil {
		// 返回默认配置
		return &Config{
			Server: ServerConfig{
				Port: 8070,
				Host: "0.0.0.0",
				Mode: "release",
			},
		}
	}
	return globalConfig
}

// GetServer 获取服务器配置
func GetServer() ServerConfig {
	return Get().Server
}

// GetDatabase 获取数据库配置
func GetDatabase() DatabaseConfig {
	return Get().Database
}

// GetDatalayers 获取 Datalayers 配置
func GetDatalayers() DatalayersConfig {
	return Get().Datalayers
}

// GetLog 获取日志配置
func GetLog() LogConfig {
	return Get().Log
}

// GetJWT 获取 JWT 配置
func GetJWT() JWTConfig {
	return Get().JWT
}

// GetServices 获取服务配置
func GetServices() ServicesConfig {
	return Get().Services
}

// GetSecurity 获取安全配置
func GetSecurity() SecurityConfig {
	return Get().Security
}

