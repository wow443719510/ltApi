package main

import (
	"context"
	"ltApi/internal/app/router"
	"ltApi/pkg/common/cache"
	"ltApi/pkg/common/config"
	"ltApi/pkg/common/db"
	"ltApi/pkg/common/logger"

	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()
	log := logger.Init(cfg)
	if g, err := db.NewMySQL(cfg); err != nil {
		log.Error("mysql_connect_failed", zap.Error(err))
	} else {
		_ = g
		log.Info("mysql_connected")
	}
	rc := cache.NewRedis(cfg)
	if err := rc.Ping(context.Background()).Err(); err != nil {
		log.Warn("redis_connect_failed", zap.Error(err))
	} else {
		log.Info("redis_connected")
	}
	r := router.New(cfg, log)
	_ = r.Run(cfg.Server.AppAddr)
}
