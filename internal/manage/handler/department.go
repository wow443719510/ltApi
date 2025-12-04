package handler

import (
    "ltApi/pkg/common/response"
    "ltApi/pkg/dto"
    "ltApi/internal/manage/service"
    "ltApi/pkg/model"
    "net/http"
    "github.com/gin-gonic/gin"
)

func DepartmentList() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.DepartmentListReq
        _ = c.ShouldBindJSON(&req)
        svc := service.NewDepartmentService()
        list, total, err := svc.List(req)
        if err != nil { response.Fail(c, 1, "query_failed"); return }
        data := model.PageRes{Data: list, Total: int64(total)}
        response.Response(c, http.StatusOK, 0, "ok", &data)
    }
}

func DepartmentSave() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.DepartmentSaveReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Fail(c, 1, "invalid_param"); return }
        if req.Name == "" { response.Fail(c, 1, "invalid_param"); return }
        svc := service.NewDepartmentService()
        out, err := svc.Save(req)
        if err != nil { response.Fail(c, 1, err.Error()); return }
        response.Response(c, http.StatusOK, 0, "ok", out)
    }
}

func DepartmentDelete() gin.HandlerFunc {
    return func(c *gin.Context) {
        var req dto.DepartmentDeleteReq
        if err := c.ShouldBindJSON(&req); err != nil { response.Fail(c, 1, "invalid_param"); return }
        if len(req.IDs) == 0 { response.Fail(c, 1, "invalid_param"); return }
        svc := service.NewDepartmentService()
        if err := svc.Delete(req); err != nil { response.Fail(c, 1, err.Error()); return }
        response.Success(c)
    }
}

func DepartmentTree() gin.HandlerFunc {
    return func(c *gin.Context) {
        svc := service.NewDepartmentService()
        nodes, err := svc.Tree()
        if err != nil { response.Fail(c, 1, "query_failed"); return }
        response.Response(c, http.StatusOK, 0, "ok", nodes)
    }
}
