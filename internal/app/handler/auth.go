package handler

import (
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/auth"
    "ltApi/pkg/common/response"
    "ltApi/pkg/dto"
    "net/http"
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
        if err != nil { response.Fail(c, 1, "token_error"); return }
        response.Response(c, http.StatusOK, 0, "ok", dto.AuthToken{Token: token})
    }
}
