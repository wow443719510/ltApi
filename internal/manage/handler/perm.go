package handler

import (
	"ltApi/pkg/common/conv"
	"ltApi/pkg/common/response"
	"ltApi/pkg/dto"
	"ltApi/pkg/model"
	"ltApi/pkg/repo"

	"github.com/gin-gonic/gin"
)

func PermList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PermListReq
		_ = c.ShouldBindJSON(&req)
		rows, total, err := repo.ListPerm(repo.PermQuery{
			Keyword: req.Keyword,
			MenuID:  req.MenuID,
			Type:    req.Type,
			Status:  req.Status,
			Limit:   req.Limit,
			Offset:  req.Offset,
		})
		if err != nil {
			response.Error(c, 1, "query_failed")
			return
		}
		list := make([]dto.PermItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		response.OK(c, response.PageData[dto.PermItem]{
			List:       list,
			Total:      total,
			NextOffset: req.Offset + len(list),
		})
	}
}

func PermSave() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PermSaveReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, 1, "invalid_param")
			return
		}
		if req.Code == "" || req.Name == "" {
			response.Error(c, 1, "invalid_param")
			return
		}
		m := &model.Permission{ID: req.ID, Code: req.Code, Name: req.Name, Type: req.Type, ParentID: req.ParentID, MenuID: req.MenuID, Method: req.Method, Path: req.Path, Status: req.Status, Remark: req.Remark}
		if err := repo.SavePerm(m); err != nil {
			response.Error(c, 1, "save_failed")
			return
		}
		var out dto.PermItem
		_ = conv.Struct(&out, m)
		response.OK(c, out)
	}
}

func PermDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req dto.PermDeleteReq
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, 1, "invalid_param")
			return
		}
		if len(req.IDs) == 0 {
			response.Error(c, 1, "invalid_param")
			return
		}
		if err := repo.DeletePerm(req.IDs); err != nil {
			response.Error(c, 1, "delete_failed")
			return
		}
		response.OKMsg(c, "ok")
	}
}
