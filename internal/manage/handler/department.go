package handler

import (
    "ltApi/pkg/common/response"
    "ltApi/pkg/common/conv"
    "ltApi/pkg/dto"
    "ltApi/pkg/model"
    "ltApi/pkg/repo"
    "github.com/gin-gonic/gin"
)

func DepartmentList() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.DepartmentListReq
        _ = c.ShouldBindJSON(&req)
        rows, total, err := repo.ListDepartment(repo.DepartmentQuery{
            Keyword:  req.Keyword,
            ParentID: req.ParentID,
            Status:   req.Status,
            Limit:    req.Limit,
            Offset:   req.Offset,
        })
        if err != nil { response.Error(c, 1, "query_failed"); return }
        list := make([]dto.DepartmentItem, 0, len(rows))
        _ = conv.Scan(&list, &rows)
        response.OK(c, response.PageData[dto.DepartmentItem]{
            List: list,
            Total: total,
            NextOffset: req.Offset + len(list),
        })
    }
}

func DepartmentSave() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.DepartmentSaveReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Error(c, 1, "invalid_param"); return }
        if req.Name == "" { response.Error(c, 1, "invalid_param"); return }
        m := &model.Department{ID: req.ID, Name: req.Name, ParentID: req.ParentID, Status: req.Status, Remark: req.Remark}
        if err := repo.SaveDepartment(m); err != nil { response.Error(c, 1, "save_failed"); return }
        var out dto.DepartmentItem
        _ = conv.Struct(&out, m)
        response.OK(c, out)
    }
}

func DepartmentDelete() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.DepartmentDeleteReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Error(c, 1, "invalid_param"); return }
        if len(req.IDs) == 0 { response.Error(c, 1, "invalid_param"); return }
        if err := repo.DeleteDepartment(req.IDs); err != nil { response.Error(c, 1, "delete_failed"); return }
        response.OKMsg(c, "ok")
    }
}
