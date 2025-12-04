package handler

import (
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/auth"
    "ltApi/pkg/common/response"
    "ltApi/pkg/dto"
    "github.com/gin-gonic/gin"
)

func MiniLogin(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.MiniLoginReq
        _ = c.ShouldBindJSON(&req)
        cl := auth.Claims{
            TenantID: req.TenantID,
            UID: req.Code,
            Roles: []string{"mini_user"},
            DataScope: "self",
        }
        token, err := auth.CreateToken(cfg, cl)
        if err != nil {
            response.Error(c, 1, "token_error")
            return
        }
        response.OK(c, dto.AuthToken{Token: token})
    }
}
