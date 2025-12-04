package handler

import (
	"ltApi/pkg/common/auth"
	"ltApi/pkg/common/conv"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ManageList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ManageListReq
		_ = c.ShouldBindJSON(&req)
		rows, total, err := repo.ListManage(repo.ManageQuery{Keyword: req.Keyword, DeptID: req.DeptID, Status: req.Status, Limit: req.Limit, Offset: req.Offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		list := make([]dto.ManageItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		data := model.PageRes{Data: list, Total: total}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func ManageSave() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ManageSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if req.Username == "" {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m := &model.Manage{ID: req.ID, Username: req.Username, RealName: req.RealName, Mobile: req.Mobile, Email: req.Email, Avatar: req.Avatar, Gender: req.Gender, IdCard: req.IdCard, Status: req.Status, DeptID: req.DeptID, EmployeeNo: req.EmployeeNo, Remark: req.Remark}
		if req.Password != "" {
			if hpw, err := auth.HashPassword(req.Password); err == nil {
				m.Password = hpw
			} else {
				response.Fail(c, 1, "invalid_param")
				return
			}
		}
		if err := repo.SaveManage(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		var out dto.ManageItem
		_ = conv.Struct(&out, m)
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func ManageDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ManageDeleteReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if len(req.IDs) == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if err := repo.DeleteManage(req.IDs); err != nil {
			response.Fail(c, 1, "delete_failed")
			return
		}
		response.Success(c)
	}
}
