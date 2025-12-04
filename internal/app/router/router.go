package router

import (
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/middleware"
    "ltApi/internal/app/handler"
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func New(cfg *config.Config, log *zap.Logger) *gin.Engine {
    r := gin.New()
    r.Use(gin.Recovery())
    r.Use(middleware.RequestID())
    r.Use(middleware.CORS())
    r.Use(middleware.PostOnly())
    r.Use(middleware.Logger(log))
    r.Use(middleware.Tenant(cfg))

    r.POST("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"code":0, "message":"ok"}) })

    r.POST("/mini/auth/login", handler.MiniLogin(cfg))

    return r
}
