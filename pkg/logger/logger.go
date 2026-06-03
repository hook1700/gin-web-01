package logger

import (
	"context"
	"os"
	"path/filepath"

	"gin-web-01/pkg/config"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

// TraceIDKey 用于从 context 中获取 trace_id
const TraceIDKey = "trace_id"

var (
	// L 全局 logger
	L *zap.Logger
	// S 全局 SugaredLogger
	S *zap.SugaredLogger
)

// Init 初始化日志
func Init(cfg config.LogConfig) error {
	// 确保日志目录存在
	if cfg.Filename != "" {
		logDir := filepath.Dir(cfg.Filename)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			return err
		}
	}

	level := parseLevel(cfg.Level)
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	cores := make([]zapcore.Core, 0, 2)

	// 文件输出
	if cfg.Filename != "" {
		fileWriter := &lumberjack.Logger{
			Filename:   cfg.Filename,
			MaxSize:    cfg.MaxSize,
			MaxAge:     cfg.MaxAge,
			MaxBackups: cfg.MaxBackups,
			Compress:   cfg.Compress,
		}
		fileEncoder := zapcore.NewJSONEncoder(encoderConfig)
		cores = append(cores, zapcore.NewCore(fileEncoder, zapcore.AddSync(fileWriter), level))
	}

	// 控制台输出
	if cfg.Console {
		consoleEncoderConfig := encoderConfig
		consoleEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		consoleEncoder := zapcore.NewConsoleEncoder(consoleEncoderConfig)
		cores = append(cores, zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), level))
	}

	core := zapcore.NewTee(cores...)
	L = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	S = L.Sugar()
	return nil
}

func parseLevel(s string) zapcore.Level {
	switch s {
	case "debug":
		return zapcore.DebugLevel
	case "info":
		return zapcore.InfoLevel
	case "warn":
		return zapcore.WarnLevel
	case "error":
		return zapcore.ErrorLevel
	default:
		return zapcore.InfoLevel
	}
}

// WithCtx 返回携带 trace_id 的 Logger
// 用法: logger.WithCtx(c).Info("msg", zap.String("key", "val"))
func WithCtx(ctx context.Context) *zap.Logger {
	if ctx == nil {
		return L
	}
	if traceID, ok := ctx.Value(TraceIDKey).(string); ok && traceID != "" {
		return L.With(zap.String("trace_id", traceID))
	}
	return L
}

// WithCtxSugar 返回携带 trace_id 的 SugaredLogger
// 用法: logger.WithCtxSugar(c).Infow("msg", "key", val)
func WithCtxSugar(ctx context.Context) *zap.SugaredLogger {
	return WithCtx(ctx).Sugar()
}

// 便捷函数（不带 trace_id）
func Debug(msg string, fields ...zap.Field) { L.Debug(msg, fields...) }
func Info(msg string, fields ...zap.Field)  { L.Info(msg, fields...) }
func Warn(msg string, fields ...zap.Field)  { L.Warn(msg, fields...) }
func Error(msg string, fields ...zap.Field) { L.Error(msg, fields...) }
func Fatal(msg string, fields ...zap.Field) { L.Fatal(msg, fields...) }

func Debugf(template string, args ...interface{}) { S.Debugf(template, args...) }
func Infof(template string, args ...interface{})  { S.Infof(template, args...) }
func Warnf(template string, args ...interface{})  { S.Warnf(template, args...) }
func Errorf(template string, args ...interface{}) { S.Errorf(template, args...) }

// 便捷函数 - 支持任意类型参数（key-value 对形式）
// 用法: logger.Infow("msg", "key1", val1, "key2", val2)
func Debugw(msg string, keysAndValues ...interface{}) { S.Debugw(msg, keysAndValues...) }
func Infow(msg string, keysAndValues ...interface{})  { S.Infow(msg, keysAndValues...) }
func Warnw(msg string, keysAndValues ...interface{})  { S.Warnw(msg, keysAndValues...) }
func Errorw(msg string, keysAndValues ...interface{}) { S.Errorw(msg, keysAndValues...) }
func Fatalw(msg string, keysAndValues ...interface{}) { S.Fatalw(msg, keysAndValues...) }

// 便捷函数 - 纯 interface{} 参数，自动处理
// 用法: logger.Debugs("msg", err) 或 logger.Infos("msg", "detail", obj)
func Debugs(args ...interface{}) { S.Debug(args...) }
func Infos(args ...interface{})  { S.Info(args...) }
func Warns(args ...interface{})  { S.Warn(args...) }
func Errors(args ...interface{}) { S.Error(args...) }
func Fatals(args ...interface{}) { S.Fatal(args...) }

// Sync 程序退出前刷新缓冲
func Sync() {
	if L != nil {
		_ = L.Sync()
	}
}
