package handler

import (
	"ltApi/internal/manage/service"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SystemMenuList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in dto.SystemMenuListReq
		_ = c.ShouldBindJSON(&in)
		in.Normalize()
		limit, offset := in.LimitOffset()
		svc := service.NewMenuService()
		list, total, err := svc.List(dto.MenuListReq{Keyword: in.Keyword, ParentID: in.ParentID, Status: in.Status, Limit: limit, Offset: offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		data := model.PageRes{Data: list, Total: int64(total)}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func SystemMenuTree() gin.HandlerFunc {
	return func(c *gin.Context) {
		svc := service.NewMenuService()
		tree, err := svc.Tree()
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", tree)
	}
}

func SystemMenuDetail() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m, err := repo.GetPermByID(in.ID)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		out := dto.MenuItem{ID: m.ID, Name: m.Name, Path: m.Path, ParentID: m.ParentID, OrderNo: m.Sort, Status: m.Status, Hidden: false}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemMenuCreate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.MenuSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewMenuService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemMenuUpdate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.MenuSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		svc := service.NewMenuService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemMenuDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if err := repo.DeletePerm([]uint{in.ID}); err != nil {
			response.Fail(c, 1, "delete_failed")
			return
		}
		response.Success(c)
	}
}
