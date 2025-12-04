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

func SystemManageList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Page     int    `json:"page"`
			PageSize int    `json:"pageSize"`
			Keyword  string `json:"keyword"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.Page <= 0 {
			in.Page = 1
		}
		if in.PageSize <= 0 || in.PageSize > 200 {
			in.PageSize = 20
		}
		limit, offset := in.PageSize, (in.Page-1)*in.PageSize
		rows, total, err := repo.ListManage(repo.ManageQuery{Keyword: in.Keyword, Limit: limit, Offset: offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		list := make([]dto.ManageItemResp, 0, len(rows))
		for _, m := range rows {
			var item dto.ManageItemResp
			_ = conv.Struct(&item, m)
			if names, err := repo.RoleNamesByManage(m.ID); err == nil && len(names) > 0 {
				item.RoleNames = names
			}
			list = append(list, item)
		}
		data := gin.H{"list": list, "total": total, "page": in.Page, "pageSize": in.PageSize}
		response.Response(c, http.StatusOK, 0, "ok", data)
	}
}

func SystemManageDetail() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m, err := repo.GetManageByID(in.ID)
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		var out dto.ManageDetailResp
		_ = conv.Struct(&out, m)
		ids, _ := repo.RoleIDsByManage(in.ID)
		if len(ids) > 0 {
			out.RoleId = ids[0]
		}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemManageCreate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Username   string `json:"username"`
			Password   string `json:"password"`
			RealName   string `json:"realName"`
			Mobile     string `json:"mobile"`
			Email      string `json:"email"`
			Avatar     string `json:"avatar"`
			Gender     int    `json:"gender"`
			IdCard     string `json:"idCard"`
			Status     int    `json:"status"`
			DeptID     uint   `json:"deptId"`
			EmployeeNo string `json:"employeeNo"`
			Remark     string `json:"remark"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if in.Username == "" || in.Password == "" {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m := &model.Manage{Username: in.Username, RealName: in.RealName, Mobile: in.Mobile, Email: in.Email, Avatar: in.Avatar, Gender: in.Gender, IdCard: in.IdCard, Status: in.Status, DeptID: in.DeptID, EmployeeNo: in.EmployeeNo, Remark: in.Remark}
		if hpw, err := auth.HashPassword(in.Password); err == nil {
			m.Password = hpw
		} else {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if err := repo.SaveManage(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		out := map[string]any{"id": m.ID, "username": m.Username, "realName": m.RealName, "mobile": m.Mobile, "email": m.Email}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemManageUpdate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID         uint   `json:"id"`
			RealName   string `json:"realName"`
			Mobile     string `json:"mobile"`
			Email      string `json:"email"`
			Avatar     string `json:"avatar"`
			Gender     int    `json:"gender"`
			IdCard     string `json:"idCard"`
			Status     int    `json:"status"`
			DeptID     uint   `json:"deptId"`
			EmployeeNo string `json:"employeeNo"`
			Remark     string `json:"remark"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		m := &model.Manage{ID: in.ID, RealName: in.RealName, Mobile: in.Mobile, Email: in.Email, Avatar: in.Avatar, Gender: in.Gender, IdCard: in.IdCard, Status: in.Status, DeptID: in.DeptID, EmployeeNo: in.EmployeeNo, Remark: in.Remark}
		if err := repo.SaveManage(m); err != nil {
			response.Fail(c, 1, "save_failed")
			return
		}
		out := map[string]any{"id": m.ID, "username": m.Username, "realName": m.RealName, "mobile": m.Mobile, "email": m.Email}
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemManageDelete() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			ID uint `json:"id"`
		}
		_ = c.ShouldBindJSON(&in)
		if in.ID == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if err := repo.DeleteManage([]uint{in.ID}); err != nil {
			response.Fail(c, 1, "delete_failed")
			return
		}
		response.Success(c)
	}
}
