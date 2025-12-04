package handler

import (
    "ltApi/pkg/repo"
    "ltApi/pkg/dto"
    "ltApi/pkg/model"
    "ltApi/pkg/common/response"
    "ltApi/pkg/common/conv"
    "github.com/gin-gonic/gin"
)

func RoleList() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.RoleListReq
        _ = c.ShouldBindJSON(&req)
        rows, total, err := repo.ListRole(repo.RoleQuery{
            Keyword: req.Keyword,
            Status:  req.Status,
            Limit:   req.Limit,
            Offset:  req.Offset,
        })
        if err != nil {
            response.Error(c, 1, "query_failed")
            return
        }
        list := make([]dto.RoleItem, 0, len(rows))
        _ = conv.Scan(&list, &rows)
        response.OK(c, response.PageData[dto.RoleItem]{
            List: list,
            Total: total,
            NextOffset: req.Offset + len(list),
        })
    }
}

func RoleSave() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.RoleSaveReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Error(c, 1, "invalid_param"); return }
        if req.Name == "" || req.Code == "" { response.Error(c, 1, "invalid_param"); return }
        m := &model.Role{ID: req.ID, Name: req.Name, Code: req.Code, Status: req.Status, Remark: req.Remark}
        if err := repo.SaveRole(m); err != nil { response.Error(c, 1, "save_failed"); return }
        var out dto.RoleItem
        _ = conv.Struct(&out, m)
        response.OK(c, out)
    }
}

func RoleDelete() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.RoleDeleteReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Error(c, 1, "invalid_param"); return }
        if len(req.IDs) == 0 { response.Error(c, 1, "invalid_param"); return }
        if err := repo.DeleteRole(req.IDs); err != nil { response.Error(c, 1, "delete_failed"); return }
        response.OKMsg(c, "ok")
    }
}
