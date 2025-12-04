package logger

import (
    "ltApi/pkg/common/config"
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

func Init(cfg *config.Config) *zap.Logger {
    level := zapcore.InfoLevel
    if cfg.LogLevel == "debug" {
        level = zapcore.DebugLevel
    } else if cfg.LogLevel == "warn" {
        level = zapcore.WarnLevel
    } else if cfg.LogLevel == "error" {
        level = zapcore.ErrorLevel
    }
    c := zap.NewProductionConfig()
    c.Level = zap.NewAtomicLevelAt(level)
    c.Encoding = "json"
    l, _ := c.Build()
    return l
}

