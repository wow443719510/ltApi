package middleware

import (
	"ltApi/pkg/common/auth"
	"ltApi/pkg/common/response"
	"ltApi/pkg/repo"
	"strings"

	"github.com/gin-gonic/gin"
)

func PermGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/healthz" || strings.HasPrefix(p, "/auth/") {
			c.Next()
			return
		}
		clRaw, ok := c.Get("claims")
		if !ok {
			response.Error(c, 401, "unauthorized")
			c.Abort()
			return
		}
		cl, ok := clRaw.(*auth.Claims)
		if !ok {
			response.Error(c, 401, "unauthorized")
			c.Abort()
			return
		}
		for _, r := range cl.Roles {
			if r == "admin" {
				c.Next()
				return
			}
		}
		allowed, err := repo.RolesHavePerm(cl.Roles, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			response.Error(c, 500, "perm_check_failed")
			c.Abort()
			return
		}
		if !allowed {
			response.Error(c, 403, "forbidden")
			c.Abort()
			return
		}
		c.Next()
	}
}
