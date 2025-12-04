package main

import (
    "context"
    "ltApi/pkg/common/cache"
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/db"
    "ltApi/pkg/common/infra"
    "ltApi/pkg/common/logger"
    "ltApi/internal/manage/migrate"
    "ltApi/internal/manage/router"
    "go.uber.org/zap"
)

func main() {
    cfg := config.Load()
    log := logger.Init(cfg)
    if g, err := db.NewMySQL(cfg); err != nil {
        log.Error("mysql_connect_failed", zap.Error(err))
    } else {
        infra.SetDB(g)
        log.Info("mysql_connected")
    }
    rc := cache.NewRedis(cfg)
    if err := rc.Ping(context.Background()).Err(); err != nil {
        infra.SetRedis(nil)
        log.Warn("redis_connect_failed", zap.Error(err))
    } else {
        infra.SetRedis(rc)
        log.Info("redis_connected")
    }
    infra.SetLogger(log)
    _ = migrate.AutoMigrateAll()
    r := router.New(cfg, log)
    _ = r.Run(cfg.Server.ManageAddr)
}
