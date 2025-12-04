package handler

import (
    "time"
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/auth"
    "ltApi/pkg/common/response"
    "ltApi/pkg/common/infra"
    "ltApi/pkg/dto"
    "github.com/gin-gonic/gin"
)

func Login(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.LoginReq
        _ = c.ShouldBindJSON(&req)
        cl := auth.Claims{
            TenantID: req.TenantID,
            UID: req.Username,
            Roles: []string{"admin"},
            DataScope: "all",
        }
        token, err := auth.CreateToken(cfg, cl)
        if err != nil {
            response.Error(c, 1, "token_error")
            return
        }
        response.OK(c, dto.AuthToken{Token: token})
    }
}

func Profile() gin.HandlerFunc {
    return func(c *gin.Context) {
        response.OK(c, dto.ProfileData{
            RouteTree: []any{},
            PermCodes: []string{},
            Roles: []string{"admin"},
            DataScope: "all",
        })
    }
}

func Logout() gin.HandlerFunc {
    return func(c *gin.Context) {
        h := c.GetHeader("Authorization")
        if len(h) > 7 {
            token := h[7:]
            if r := infra.Redis(); r != nil {
                ttl := 60 * 60
                if v := c.Request.Context().Value("cfg"); v != nil {
                    if cfg, ok := v.(*config.Config); ok {
                        ttl = cfg.JWT.ExpiresMinutes * 60
                    }
                }
                _ = r.Set(c.Request.Context(), "jwt:blacklist:"+token, "1", time.Duration(ttl)*time.Second).Err()
            }
        }
        response.OKMsg(c, "ok")
    }
}
