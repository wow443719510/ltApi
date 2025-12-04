package middleware

import (
    "strings"
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/response"
    "ltApi/pkg/common/infra"
    "ltApi/pkg/common/auth"
    "github.com/gin-gonic/gin"
)

func Auth(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        p := c.Request.URL.Path
        if p == "/healthz" || strings.HasPrefix(p, "/auth/") {
            c.Next()
            return
        }
        h := c.GetHeader("Authorization")
        if !strings.HasPrefix(strings.ToLower(h), "bearer ") {
            response.Error(c, 401, "unauthorized")
            c.Abort()
            return
        }
        token := strings.TrimSpace(h[len("Bearer "):])
        cl, err := auth.ParseToken(cfg, token)
        if err != nil {
            response.Error(c, 401, "invalid_token")
            c.Abort()
            return
        }
        if r := infra.Redis(); r != nil {
            if v := r.Get(c.Request.Context(), "jwt:blacklist:"+token).Val(); v == "1" {
                response.Error(c, 401, "token_revoked")
                c.Abort()
                return
            }
        }
        c.Set("claims", cl)
        c.Next()
    }
}

