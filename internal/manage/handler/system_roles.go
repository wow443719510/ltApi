package handler

import (
	"ltApi/internal/manage/service"
	"ltApi/pkg/common/conv"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SystemRoleList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in dto.SystemRoleListReq
		_ = c.ShouldBindJSON(&in)
		in.Normalize()
		limit, offset := in.LimitOffset()
		rows, total, err := repo.ListRole(repo.RoleQuery{Keyword: in.Keyword, Status: in.Status, Limit: limit, Offset: offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		list := make([]dto.RoleItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		data := model.PageRes{Data: list, Total: total}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func SystemRoleAll() gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := repo.AllRoles()
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		list := make([]dto.RoleItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		response.Response(c, http.StatusOK, 0, "ok", list)
	}
}

func SystemRoleDetail() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m, err := repo.GetRoleByID(in.ID)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		var out dto.RoleItem
		_ = conv.Struct(&out, m)
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemRoleCreate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RoleSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m := &model.Role{ID: 0, Name: req.Name, Code: req.Code, Status: req.Status, Remark: req.Remark}
		if err := repo.SaveRole(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		var out dto.RoleItem
		_ = conv.Struct(&out, m)
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemRoleUpdate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RoleSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m := &model.Role{ID: req.ID, Name: req.Name, Code: req.Code, Status: req.Status, Remark: req.Remark}
		if err := repo.SaveRole(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		var out dto.RoleItem
		_ = conv.Struct(&out, m)
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemRoleDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if err := repo.DeleteRole([]uint{in.ID}); err != nil {
			response.Fail(c, 1, "delete_failed")
			return
		}
		response.Success(c)
	}
}

func SystemRolesAssign() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ManageId uint   `json:"manageId"`
			RoleIds  []uint `json:"roleIds"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		req := dto.ManageRoleAssignReq{ManageID: in.ManageId, RoleIDs: in.RoleIds}
		if req.ManageID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewManageService()
		if err := svc.AssignRoles(req); err != nil {
			response.Fail(c, 1, "assign_failed")
			return
		}
		response.Success(c)
	}
}
