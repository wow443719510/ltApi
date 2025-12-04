package handler

import (
	"ltApi/internal/manage/service"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func RoleList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RoleListReq
		_ = c.ShouldBindJSON(&req)
		svc := service.NewRoleService()
		list, total, err := svc.List(req)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		data := model.PageRes{Data: list, Total: int64(total)}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func RoleSave() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RoleSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewRoleService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func RoleDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.RoleDeleteReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewRoleService()
		if err := svc.Delete(req); err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Success(c)
	}
}
