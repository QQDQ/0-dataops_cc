package logger

import (
	"io"
	"os"
	"sync"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	defaultLogger *logrus.Logger
	once          sync.Once
)

// Options 日志配置选项
type Options struct {
	Level      string // trace, debug, info, warn, error, fatal
	Output     string // console, file
	File       string // 日志文件路径
	MaxSize    int    // 单个日志文件最大大小 (MB)
	MaxBackups int    // 保留的旧日志文件数量
	MaxAge     int    // 保留天数
	Compress   bool   // 是否压缩旧日志
}

// Initialize 初始化日志
func Initialize(opts Options) error {
	var err error
	once.Do(func() {
		defaultLogger = logrus.New()
		defaultLogger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})

		// 设置日志级别
		level, err := logrus.ParseLevel(opts.Level)
		if err != nil {
			level = logrus.InfoLevel
		}
		defaultLogger.SetLevel(level)

		// 设置输出
		var writer io.Writer
		if opts.Output == "file" && opts.File != "" {
			writer = &lumberjack.Logger{
				Filename:   opts.File,
				MaxSize:    opts.MaxSize,
				MaxBackups: opts.MaxBackups,
				MaxAge:     opts.MaxAge,
				Compress:   opts.Compress,
			}
		} else {
			writer = os.Stdout
		}
		defaultLogger.SetOutput(writer)
	})
	return err
}

// GetLogger 获取日志实例
func GetLogger() *logrus.Logger {
	if defaultLogger == nil {
		// 默认配置
		_ = Initialize(Options{
			Level:  "info",
			Output: "console",
		})
	}
	return defaultLogger
}

// Trace logs a message at level Trace
func Trace(args ...interface{}) {
	GetLogger().Trace(args...)
}

// Tracef logs a message at level Trace with format
func Tracef(format string, args ...interface{}) {
	GetLogger().Tracef(format, args...)
}

// Debug logs a message at level Debug
func Debug(args ...interface{}) {
	GetLogger().Debug(args...)
}

// Debugf logs a message at level Debug with format
func Debugf(format string, args ...interface{}) {
	GetLogger().Debugf(format, args...)
}

// Info logs a message at level Info
func Info(args ...interface{}) {
	GetLogger().Info(args...)
}

// Infof logs a message at level Info with format
func Infof(format string, args ...interface{}) {
	GetLogger().Infof(format, args...)
}

// Warn logs a message at level Warn
func Warn(args ...interface{}) {
	GetLogger().Warn(args...)
}

// Warnf logs a message at level Warn with format
func Warnf(format string, args ...interface{}) {
	GetLogger().Warnf(format, args...)
}

// Error logs a message at level Error
func Error(args ...interface{}) {
	GetLogger().Error(args...)
}

// Errorf logs a message at level Error with format
func Errorf(format string, args ...interface{}) {
	GetLogger().Errorf(format, args...)
}

// Fatal logs a message at level Fatal and exit
func Fatal(args ...interface{}) {
	GetLogger().Fatal(args...)
}

// Fatalf logs a message at level Fatal with format and exit
func Fatalf(format string, args ...interface{}) {
	GetLogger().Fatalf(format, args...)
}

// WithField 添加字段
func WithField(key string, value interface{}) *logrus.Entry {
	return GetLogger().WithField(key, value)
}

// WithFields 添加多个字段
func WithFields(fields logrus.Fields) *logrus.Entry {
	return GetLogger().WithFields(fields)
}

