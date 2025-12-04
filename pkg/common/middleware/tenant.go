package middleware

import (
    "strings"
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/auth"
    "github.com/gin-gonic/gin"
)

func Tenant(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        var tenant string
        if token != "" {
            if strings.HasPrefix(token, "Bearer ") {
                token = strings.TrimPrefix(token, "Bearer ")
            }
            cl, err := auth.ParseToken(cfg, token)
            if err == nil {
                tenant = cl.TenantID
            }
        }
        if tenant == "" {
            tenant = c.GetHeader("X-Tenant-Id")
        }
        if tenant != "" {
            c.Set("tenant_id", tenant)
        }
        c.Next()
    }
}

