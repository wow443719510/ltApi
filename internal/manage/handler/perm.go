package handler

import (
	"ltApi/internal/manage/service"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

func PermList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PermListReq
		_ = c.ShouldBindJSON(&req)
		svc := service.NewPermService()
		list, total, err := svc.List(req)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		data := model.PageRes{Data: list, Total: int64(total)}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func PermSave() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PermSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewPermService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func PermDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PermDeleteReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if len(req.IDs) == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewPermService()
		if err := svc.Delete(req); err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Success(c)
	}
}
