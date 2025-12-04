package handler

import (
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
		rows, total, err := repo.ListDepartment(repo.DepartmentQuery{Keyword: in.Keyword, ParentID: in.ParentID, Status: in.Status, Limit: limit, Offset: offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		list := make([]dto.DepartmentItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		data := model.PageRes{Data: list, Total: total}
		response.Response(c, http.StatusOK, 0, "ok", data)
	}
}

func SystemDepartmentTree() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ParentId uint `json:"parentId"`
		}
		_ = c.ShouldBindJSON(&in)
		rows, err := repo.AllDepartments()
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		byParent := map[uint][]model.Department{}
		for _, d := range rows {
			byParent[d.ParentID] = append(byParent[d.ParentID], d)
		}
		var mk func(uint) []dto.DepartmentNode
		mk = func(pid uint) []dto.DepartmentNode {
			out := []dto.DepartmentNode{}
			for _, d := range byParent[pid] {
				n := dto.DepartmentNode{ID: d.ID, Name: d.Name, ParentID: d.ParentID, Status: d.Status}
				n.Children = mk(d.ID)
				out = append(out, n)
			}
			return out
		}
		start := in.ParentId
		response.Response(c, http.StatusOK, 0, "ok", gin.H{"list": mk(start)})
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
		m := &model.Department{ID: 0, Name: req.Name, ParentID: req.ParentID, Status: req.Status, Remark: req.Remark}
		if err := repo.SaveDepartment(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		var out dto.DepartmentItem
		_ = conv.Struct(&out, m)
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
		m := &model.Department{ID: req.ID, Name: req.Name, ParentID: req.ParentID, Status: req.Status, Remark: req.Remark}
		if err := repo.SaveDepartment(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		var out dto.DepartmentItem
		_ = conv.Struct(&out, m)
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
