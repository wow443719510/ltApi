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
	r.POST("/manage/auth/login", handler.Login(cfg))
	r.POST("/manage/auth/logout", handler.Logout())
	// manage prefixed group to simplify frontend proxy
	mg := r.Group("/manage")
	mg.Use(middleware.Auth(cfg))
	mg.Use(middleware.PermGuard())
	mg.POST("/auth/profile", handler.Profile(cfg))
	mg.POST("/auth/userinfo", handler.Userinfo(cfg))
	mg.POST("/auth/menus", handler.Menus(cfg))
	mg.POST("/db/tables", handler.DBTables())
	mg.POST("/db/rows", handler.DBRows())
	// alias for frontend /system/manages/*
	mg.POST("/system/manages/list", handler.SystemManageList())
	mg.POST("/system/manages/detail", handler.SystemManageDetail())
	mg.POST("/system/manages/create", handler.SystemManageCreate())
	mg.POST("/system/manages/update", handler.SystemManageUpdate())
	mg.POST("/system/manages/delete", handler.SystemManageDelete())
	// mg.POST("/department/list", handler.DepartmentList())
	// mg.POST("/department/save", handler.DepartmentSave())
	// mg.POST("/department/delete", handler.DepartmentDelete())
	// mg.POST("/department/tree", handler.DepartmentTree())
	// mg.POST("/perm/list", handler.PermList())
	// mg.POST("/perm/save", handler.PermSave())
	// mg.POST("/perm/delete", handler.PermDelete())
	mg.POST("/system/permissions/list", handler.SystemPermList())
	mg.POST("/system/permissions/tree", handler.SystemPermTree())
	mg.POST("/system/permissions/detail", handler.SystemPermDetail())
	mg.POST("/system/permissions/create", handler.SystemPermCreate())
	mg.POST("/system/permissions/update", handler.SystemPermUpdate())
	mg.POST("/system/permissions/delete", handler.SystemPermDelete())
	mg.POST("/system/permissions/assign", handler.SystemPermAssign())
	mg.POST("/system/roles/list", handler.SystemRoleList())
	mg.POST("/system/roles/all", handler.SystemRoleAll())
	mg.POST("/system/roles/detail", handler.SystemRoleDetail())
	mg.POST("/system/roles/create", handler.SystemRoleCreate())
	mg.POST("/system/roles/update", handler.SystemRoleUpdate())
	mg.POST("/system/roles/delete", handler.SystemRoleDelete())
	mg.POST("/system/roles/assign", handler.SystemRolesAssign())
	mg.POST("/system/menus/list", handler.SystemMenuList())
	mg.POST("/system/menus/tree", handler.SystemMenuTree())
	mg.POST("/system/menus/detail", handler.SystemMenuDetail())
	mg.POST("/system/menus/create", handler.SystemMenuCreate())
	mg.POST("/system/menus/update", handler.SystemMenuUpdate())
	mg.POST("/system/menus/delete", handler.SystemMenuDelete())
	// alias for frontend /system/depts/*
	mg.POST("/system/depts/tree", handler.SystemDepartmentTree())
	mg.POST("/system/depts/detail", handler.SystemDepartmentDetail())
	mg.POST("/system/depts/create", handler.SystemDepartmentCreate())
	mg.POST("/system/depts/update", handler.SystemDepartmentUpdate())
	mg.POST("/system/depts/delete", handler.SystemDepartmentDelete())

	// mg.POST("/role/perm/assign", handler.RolePermAssign())
	// mg.POST("/manage/role/assign", handler.ManageRoleAssign())
	// mg.POST("/manage/role/check", handler.ManageRoleCheck())
	return r
}
