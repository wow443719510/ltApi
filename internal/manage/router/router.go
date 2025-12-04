package router

import (
	"ltApi/internal/manage/handler"
	"ltApi/pkg/common/config"
	"ltApi/pkg/common/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func New(cfg *config.Config, log *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())
	r.Use(middleware.PostOnly())
	r.Use(middleware.Logger(log))
	r.Use(middleware.Tenant(cfg))

	r.POST("/healthz", func(c *gin.Context) { c.JSON(200, gin.H{"code": 0, "message": "ok"}) })

	r.POST("/auth/login", handler.Login(cfg))
	api := r.Group("/")
	api.Use(middleware.Auth(cfg))
	api.Use(middleware.PermGuard())
	api.POST("/auth/profile", handler.Profile())
	r.POST("/auth/logout", handler.Logout())
	api.POST("/db/tables", handler.DBTables())
	api.POST("/db/rows", handler.DBRows())
	api.POST("/manage/list", handler.ManageList())
	api.POST("/manage/save", handler.ManageSave())
	api.POST("/manage/delete", handler.ManageDelete())
	api.POST("/role/list", handler.RoleList())
	api.POST("/role/save", handler.RoleSave())
	api.POST("/role/delete", handler.RoleDelete())
	api.POST("/menu/list", handler.MenuList())
	api.POST("/menu/save", handler.MenuSave())
	api.POST("/menu/delete", handler.MenuDelete())
	api.POST("/department/list", handler.DepartmentList())
	api.POST("/department/save", handler.DepartmentSave())
	api.POST("/department/delete", handler.DepartmentDelete())
	api.POST("/perm/list", handler.PermList())
	api.POST("/perm/save", handler.PermSave())
	api.POST("/perm/delete", handler.PermDelete())

	return r
}
