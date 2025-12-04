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
        var merchant string
        if token != "" {
            if strings.HasPrefix(token, "Bearer ") {
                token = strings.TrimPrefix(token, "Bearer ")
            }
            cl, err := auth.ParseToken(cfg, token)
            if err == nil {
                if cl.MerchantID != "" { merchant = cl.MerchantID } else { merchant = cl.TenantID }
            }
        }
        if merchant == "" {
            merchant = c.GetHeader("X-Merchant-Id")
            if merchant == "" { merchant = c.GetHeader("X-Tenant-Id") }
        }
        if merchant != "" {
            c.Set("merchant_id", merchant)
            c.Set("tenant_id", merchant)
        }
        c.Next()
    }
}
