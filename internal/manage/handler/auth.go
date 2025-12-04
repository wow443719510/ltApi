package handler

import (
	"ltApi/internal/manage/service"
	"ltApi/pkg/common/auth"
	"ltApi/pkg/common/config"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/repo"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Login(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in dto.LoginCompat
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		req := dto.NormalizeLogin(in)
		svc := service.NewAuthService(cfg)
		tok, err := svc.Login(req)
		if err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		roles, _ := repo.RoleCodesByManageUsername(req.Username)
		info, _ := svc.Userinfo(req.Username, roles)
		expiresMs := time.Now().Add(time.Duration(cfg.JWT.ExpiresMinutes) * time.Minute).UnixMilli()
		response.Response(c, http.StatusOK, 0, "ok", gin.H{"token": tok.Token, "expiresAt": expiresMs, "userInfo": info})
	}
}

func Profile(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles := []string{"admin"}
		var merchant string
		if clRaw, ok := c.Get("claims"); ok {
			if cl, ok2 := clRaw.(*auth.Claims); ok2 {
				roles = cl.Roles
				merchant = cl.MerchantID
			}
		}
		svc := service.NewAuthService(cfg)
		pd, _ := svc.Profile(merchant, roles)
		response.Response(c, http.StatusOK, 0, "ok", pd)
	}
}

func Menus(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var roles []string
		var merchant string
		if clRaw, ok := c.Get("claims"); ok {
			if cl, ok2 := clRaw.(*auth.Claims); ok2 {
				roles = cl.Roles
				merchant = cl.MerchantID
			}
		}
		svc := service.NewAuthService(cfg)
		rt, _ := svc.Menus(merchant, roles)
		response.Response(c, http.StatusOK, 0, "ok", rt)
	}
}

func Userinfo(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var uid string
		var roles []string
		if clRaw, ok := c.Get("claims"); ok {
			if cl, ok2 := clRaw.(*auth.Claims); ok2 {
				uid = cl.UID
				roles = cl.Roles
			}
		}
		svc := service.NewAuthService(cfg)
		info, _ := svc.Userinfo(uid, roles)
		response.Response(c, http.StatusOK, 0, "ok", info)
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
		response.Success(c)
	}
}
