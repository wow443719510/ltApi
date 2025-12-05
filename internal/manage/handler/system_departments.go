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

func SystemDepartmentList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in dto.SystemDepartmentListReq
		_ = c.ShouldBindJSON(&in)
		in.Normalize()
		limit, offset := in.LimitOffset()
		svc := service.NewDepartmentService()
		list, total, err := svc.List(dto.DepartmentListReq{Keyword: in.Keyword, ParentID: in.ParentID, Status: in.Status, Limit: limit, Offset: offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		data := model.PageRes{Data: list, Total: int64(total)}
		response.Response(c, http.StatusOK, 0, "ok", data)
	}
}

func SystemDepartmentTree() gin.HandlerFunc {
	return func(c *gin.Context) {
		svc := service.NewDepartmentService()
		nodes, err := svc.Tree()
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", gin.H{"list": nodes})
	}
}

func SystemDepartmentDetail() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m, err := repo.GetDepartmentByID(in.ID)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		var out dto.DepartmentItem
		_ = conv.Struct(&out, m)
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemDepartmentCreate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.DepartmentSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if req.ParentID == 0 {
			var extra struct {
				ParentId uint `json:"parentId"`
			}
			_ = c.ShouldBindJSON(&extra)
			if extra.ParentId > 0 {
				req.ParentID = extra.ParentId
			}
		}
		svc := service.NewDepartmentService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemDepartmentUpdate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.DepartmentSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if req.ParentID == 0 {
			var extra struct {
				ParentId uint `json:"parentId"`
			}
			_ = c.ShouldBindJSON(&extra)
			if extra.ParentId > 0 {
				req.ParentID = extra.ParentId
			}
		}
		svc := service.NewDepartmentService()
		out, err := svc.Save(req)
		if err != nil {
			response.Fail(c, 1, err.Error())
			return
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemDepartmentDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if err := repo.DeleteDepartment([]uint{in.ID}); err != nil {
			response.Fail(c, 1, "delete_failed")
			return
		}
		response.Success(c)
	}
}
