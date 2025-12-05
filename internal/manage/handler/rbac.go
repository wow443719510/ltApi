package handler

import (
    "ltApi/pkg/common/response"
    "ltApi/pkg/dto"
    "ltApi/pkg/repo"
    "ltApi/internal/manage/service"
    "net/http"
    "github.com/gin-gonic/gin"
)

func RolePermAssign() gin.HandlerFunc {
    return func(c *gin.Context) {
        var in struct {
            RoleID        uint   `json:"role_id"`
            PermIDs       []uint `json:"perm_ids"`
            ID            uint   `json:"id"`
            PermissionIds []uint `json:"permissionIds"`
        }
        if err := c.ShouldBindJSON(&in); err != nil { response.Fail(c, 1, "invalid_param"); return }
        rid := in.ID
        if rid == 0 { rid = in.RoleID }
        perms := in.PermissionIds
        if len(perms) == 0 { perms = in.PermIDs }
        if rid == 0 { response.Fail(c, 1, "invalid_param"); return }
        req := dto.RolePermAssignReq{RoleID: rid, PermIDs: perms}
        svc := service.NewRoleService()
        if err := svc.AssignPerms(req); err != nil { response.Fail(c, 1, "assign_failed"); return }
        response.Success(c)
    }
}

func ManageRoleAssign() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.ManageRoleAssignReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Fail(c, 1, "invalid_param"); return }
        svc := service.NewManageService()
        if err := svc.AssignRoles(req); err != nil { response.Fail(c, 1, "assign_failed"); return }
        response.Success(c)
    }
}

func RolePermTree() gin.HandlerFunc {
    return func(c *gin.Context) {
        var in struct{ RoleID uint `json:"role_id"` }
        _ = c.ShouldBindJSON(&in)
        if in.RoleID == 0 { response.Fail(c, 1, "invalid_param"); return }
        menus, err := service.NewMenuService().Tree()
        if err != nil { response.Fail(c, 1, "query_failed"); return }
        // reuse system permissions tree shape, plus checkedIds
        // transform MenuNode tree into menu nodes with permissions children
        // fetch all perms and map by menuID
        type Permission struct { ID uint `json:"id"`; ParentId uint `json:"parentId"`; Name string `json:"name"`; Code string `json:"code"`; Type string `json:"type"`; Path string `json:"path"`; Component string `json:"component"`; Icon string `json:"icon"`; Sort int `json:"sort"`; Status int `json:"status"`; Children []Permission `json:"children"` }
        // gather perms
        perms, _, err := service.NewPermService().List(dto.PermListReq{Limit: 10000, Offset: 0})
        if err != nil { response.Fail(c, 1, "query_failed"); return }
        byMenu := map[uint][]Permission{}
        for _, p := range perms {
            byMenu[p.MenuID] = append(byMenu[p.MenuID], Permission{ID: p.ID, ParentId: 0, Name: p.Name, Code: p.Code, Type: p.Type, Path: p.Path, Component: "", Icon: "", Sort: 0, Status: p.Status})
        }
        var mk func([]dto.MenuNode) []Permission
        mk = func(nodes []dto.MenuNode) []Permission {
            out := []Permission{}
            for _, m := range nodes {
                node := Permission{ID: m.ID, ParentId: m.ParentID, Name: m.Name, Code: "", Type: "menu", Path: m.Path, Component: "", Icon: "", Sort: m.OrderNo, Status: m.Status}
                // children: permissions + submenus transformed
                node.Children = append(byMenu[m.ID], mk(m.Children)...)
                out = append(out, node)
            }
            return out
        }
        tree := mk(menus)
        // checked ids
        ids, err := repo.PermIDsByRole(in.RoleID)
        if err != nil { response.Fail(c, 1, "query_failed"); return }
        response.Response(c, http.StatusOK, 0, "ok", gin.H{"list": tree, "checkedIds": ids})
    }
}

func ManageRoleCheck() gin.HandlerFunc {
    return func(c *gin.Context) {
        var in struct{ ManageID uint `json:"manage_id"` }
        _ = c.ShouldBindJSON(&in)
        if in.ManageID == 0 { response.Fail(c, 1, "invalid_param"); return }
        svc := service.NewManageService()
        list, err := svc.RoleCheckList(in.ManageID)
        if err != nil { response.Fail(c, 1, "query_failed"); return }
        response.Response(c, http.StatusOK, 0, "ok", list)
    }
}
