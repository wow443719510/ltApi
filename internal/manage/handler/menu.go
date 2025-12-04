package handler

import (
	"ltApi/internal/manage/service"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func MenuList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.MenuListReq
		_ = c.ShouldBindJSON(&req)
		svc := service.NewMenuService()
		list, total, err := svc.List(req)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		data := model.PageRes{Data: list, Total: int64(total)}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func MenuSave() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.MenuSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewMenuService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func MenuDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.MenuDeleteReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewMenuService()
		if err := svc.Delete(req); err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Success(c)
	}
}

func MenuTree() gin.HandlerFunc {
	return func(c *gin.Context) {
		svc := service.NewMenuService()
		nodes, err := svc.Tree()
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", nodes)
	}
}
