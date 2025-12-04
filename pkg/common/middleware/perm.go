package middleware

import (
	"context"
	"encoding/json"
	"ltApi/pkg/common/auth"
	"ltApi/pkg/common/infra"
	"ltApi/pkg/common/response"
	"ltApi/pkg/repo"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func PermGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/healthz" || strings.Contains(p, "/auth/") {
			c.Next()
			return
		}
		clRaw, ok := c.Get("claims")
		if !ok {
			response.Fail(c, 401, "unauthorized")
			c.Abort()
			return
		}
		cl, ok := clRaw.(*auth.Claims)
		if !ok {
			response.Fail(c, 401, "unauthorized")
			c.Abort()
			return
		}
		for _, r := range cl.Roles {
			if r == "admin" {
				c.Next()
				return
			}
		}
		routeSig := c.Request.Method + " " + c.Request.URL.Path
		routes := []string{}
		if r := infra.Redis(); r != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), 200*time.Millisecond)
			defer cancel()
			roles := append([]string(nil), cl.Roles...)
			sort.Strings(roles)
			key := "perm:routes:" + strings.Join(roles, ",")
			if s, err := r.Get(ctx, key).Result(); err == nil && s != "" {
				_ = json.Unmarshal([]byte(s), &routes)
			}
			if len(routes) == 0 {
				if rs, err := repo.AllowedRoutesByRoles(cl.Roles); err == nil {
					routes = rs
					b, _ := json.Marshal(routes)
					_ = r.Set(ctx, key, string(b), 300).Err()
				}
			}
		} else {
			rs, _ := repo.AllowedRoutesByRoles(cl.Roles)
			routes = rs
		}
		allowed := false
		for _, s := range routes {
			if s == routeSig {
				allowed = true
				break
			}
		}
		if !allowed {
			response.Fail(c, 403, "forbidden")
			c.Abort()
			return
		}
		c.Next()
	}
}
