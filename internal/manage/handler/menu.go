package handler

import (
    "ltApi/pkg/repo"
    "ltApi/pkg/dto"
    "ltApi/pkg/model"
    "ltApi/pkg/common/response"
    "ltApi/pkg/common/conv"
    "github.com/gin-gonic/gin"
)

func MenuList() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.MenuListReq
        _ = c.ShouldBindJSON(&req)
        rows, total, err := repo.ListMenu(repo.MenuQuery{
            Keyword:  req.Keyword,
            ParentID: req.ParentID,
            Status:   req.Status,
            Limit:    req.Limit,
            Offset:   req.Offset,
        })
        if err != nil {
            response.Error(c, 1, "query_failed")
            return
        }
        list := make([]dto.MenuItem, 0, len(rows))
        _ = conv.Scan(&list, &rows)
        response.OK(c, response.PageData[dto.MenuItem]{
            List: list,
            Total: total,
            NextOffset: req.Offset + len(list),
        })
    }
}

func MenuSave() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.MenuSaveReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Error(c, 1, "invalid_param"); return }
        if req.Name == "" { response.Error(c, 1, "invalid_param"); return }
        m := &model.Menu{ID: req.ID, Name: req.Name, Path: req.Path, Component: req.Component, Icon: req.Icon, ParentID: req.ParentID, OrderNo: req.OrderNo, Status: req.Status, Hidden: req.Hidden, Remark: req.Remark}
        if err := repo.SaveMenu(m); err != nil { response.Error(c, 1, "save_failed"); return }
        var out dto.MenuItem
        _ = conv.Struct(&out, m)
        response.OK(c, out)
    }
}

func MenuDelete() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.MenuDeleteReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Error(c, 1, "invalid_param"); return }
        if len(req.IDs) == 0 { response.Error(c, 1, "invalid_param"); return }
        if err := repo.DeleteMenu(req.IDs); err != nil { response.Error(c, 1, "delete_failed"); return }
        response.OKMsg(c, "ok")
    }
}
