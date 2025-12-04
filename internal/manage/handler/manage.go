package handler

import (
	"ltApi/pkg/common/conv"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"

	"github.com/gin-gonic/gin"
)

func ManageList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ManageListReq
		_ = c.ShouldBindJSON(&req)
		rows, total, err := repo.ListManage(repo.ManageQuery{
			Keyword: req.Keyword,
			DeptID:  req.DeptID,
			Status:  req.Status,
			Limit:   req.Limit,
			Offset:  req.Offset,
		})
		if err != nil {
			response.Error(c, 1, "query_failed")
			return
		}
		list := make([]dto.ManageItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		response.OK(c, response.PageData[dto.ManageItem]{
			List:       list,
			Total:      total,
			NextOffset: req.Offset + len(list),
		})
	}
}

func ManageSave() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ManageSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, 1, "invalid_param")
			return
		}
		if req.Username == "" {
			response.Error(c, 1, "invalid_param")
			return
		}
		m := &model.Manage{ID: req.ID, Username: req.Username, Password: req.Password, RealName: req.RealName, Mobile: req.Mobile, Email: req.Email, Avatar: req.Avatar, Gender: req.Gender, IdCard: req.IdCard, Status: req.Status, DeptID: req.DeptID, EmployeeNo: req.EmployeeNo, Remark: req.Remark}
		if err := repo.SaveManage(m); err != nil {
			response.Error(c, 1, "save_failed")
			return
		}
		var out dto.ManageItem
		_ = conv.Struct(&out, m)
		response.OK(c, out)
	}
}

func ManageDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.ManageDeleteReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, 1, "invalid_param")
			return
		}
		if len(req.IDs) == 0 {
			response.Error(c, 1, "invalid_param")
			return
		}
		if err := repo.DeleteManage(req.IDs); err != nil {
			response.Error(c, 1, "delete_failed")
			return
		}
		response.OKMsg(c, "ok")
	}
}
