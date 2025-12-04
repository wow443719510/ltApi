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

func SystemPermList() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in dto.SystemPermListReq
		_ = c.ShouldBindJSON(&in)
		in.Normalize()
		limit, offset := in.LimitOffset()
		rows, total, err := repo.ListPerm(repo.PermQuery{Keyword: in.Keyword, MenuID: in.MenuID, Type: in.Type, Status: in.Status, Limit: limit, Offset: offset})
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		list := make([]dto.PermItem, 0, len(rows))
		_ = conv.Scan(&list, &rows)
		data := model.PageRes{Data: list, Total: total}
		response.Response(c, http.StatusOK, 0, "ok", &data)
	}
}

func SystemPermTree() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			RoleID uint `json:"roleId"`
		}
		_ = c.ShouldBindJSON(&in)
		perms, err := repo.AllPerms()
		if err != nil {
			response.Fail(c, 1, "query_failed")
			return
		}
		type Permission struct {
			ID        uint         `json:"id"`
			ParentId  uint         `json:"parentId"`
			Name      string       `json:"name"`
			Code      string       `json:"code"`
			Type      string       `json:"type"`
			Path      string       `json:"path"`
			Component string       `json:"component"`
			Icon      string       `json:"icon"`
			Sort      int          `json:"sort"`
			Status    int          `json:"status"`
			Children  []Permission `json:"children"`
		}
		byMenu := map[uint][]Permission{}
		menus := make([]model.Permission, 0)
		for _, p := range perms {
			if p.Type == "menu" && p.Status == 1 {
				menus = append(menus, p)
				continue
			}
			byMenu[p.ParentID] = append(byMenu[p.ParentID], Permission{ID: p.ID, ParentId: p.ParentID, Name: p.Name, Code: p.Code, Type: p.Type, Path: p.ApiPath, Component: "", Icon: "", Sort: 0, Status: p.Status})
		}
		var mk func(uint) []Permission
		byParent := map[uint][]model.Permission{}
		for _, m := range menus {
			byParent[m.ParentID] = append(byParent[m.ParentID], m)
		}
		mk = func(pid uint) []Permission {
			out := []Permission{}
			for _, m := range byParent[pid] {
				node := Permission{ID: m.ID, ParentId: m.ParentID, Name: m.Name, Code: "", Type: "menu", Path: m.Path, Component: m.Component, Icon: m.Icon, Sort: m.Sort, Status: m.Status}
				node.Children = append(byMenu[m.ID], mk(m.ID)...)
				out = append(out, node)
			}
			return out
		}
		var checked []uint
		if in.RoleID > 0 {
			if ids, err := repo.PermIDsByRole(in.RoleID); err == nil {
				checked = ids
			}
		}
		response.Response(c, http.StatusOK, 0, "ok", gin.H{"list": mk(0), "checkedIds": checked})
	}
}

func SystemPermDetail() gin.HandlerFunc {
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
		var out dto.PermItem
		_ = conv.Struct(&out, m)
		response.Response(c, http.StatusOK, 0, "ok", out)
	}
}

func SystemPermCreate() gin.HandlerFunc { return PermSave() }
func SystemPermUpdate() gin.HandlerFunc { return PermSave() }
func SystemPermDelete() gin.HandlerFunc {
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

func SystemPermAssign() gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			RoleId  uint   `json:"roleId"`
			PermIds []uint `json:"permIds"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Fail(c, 1, "invalid_param")
			return
		}
		if in.RoleId == 0 {
			response.Fail(c, 1, "invalid_param")
			return
		}
		req := dto.RolePermAssignReq{RoleID: in.RoleId, PermIDs: in.PermIds}
		svc := service.NewRoleService()
		if err := svc.AssignPerms(req); err != nil {
			response.Fail(c, 1, "assign_failed")
			return
		}
		response.Success(c)
	}
}
