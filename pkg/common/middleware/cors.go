package middleware

import (
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "time"
)

func CORS() gin.HandlerFunc {
    c := cors.Config{
        AllowOrigins: []string{"*"},
        AllowMethods: []string{"POST", "OPTIONS"},
        AllowHeaders: []string{"Authorization", "Content-Type", "X-Tenant-Id", "X-Request-Id"},
        ExposeHeaders: []string{"X-Request-Id"},
        MaxAge: 12 * time.Hour,
    }
    return cors.New(c)
}

