package handler

import (
    "ltApi/pkg/common/config"
    "ltApi/pkg/common/infra"
    "ltApi/pkg/common/response"
    "ltApi/pkg/dto"
    "regexp"
    "net/http"

    "github.com/gin-gonic/gin"
)

func DBTables() gin.HandlerFunc {
	return func(c *gin.Context) {
		g := infra.DB()
        if g == nil { response.Fail(c, 1, "db_not_ready"); return }
		var names []string
		var dbName string
		if v, ok := c.Request.Context().Value("cfg").(*config.Config); ok && v != nil {
			dbName = v.Database.Database
		}
		if dbName == "" {
			dbName = "lantundata"
		}
		q := "SELECT table_name FROM information_schema.tables WHERE table_schema = ? AND table_name LIKE 'lt_%'"
        if err := g.Raw(q, dbName).Scan(&names).Error; err != nil { response.Fail(c, 1, "query_failed"); return }
        response.Response(c, http.StatusOK, 0, "ok", dto.DBTables{Tables: names})
	}
}

func DBRows() gin.HandlerFunc {
	return func(c *gin.Context) {
		g := infra.DB()
        if g == nil { response.Fail(c, 1, "db_not_ready"); return }
		var req dto.DBRowsReq
		_ = c.ShouldBindJSON(&req)
		if req.Table == "" {
			req.Table = "lt_manage"
		}
		re := regexp.MustCompile(`^lt_[a-zA-Z0-9_]+$`)
        if !re.MatchString(req.Table) { response.Fail(c, 1, "invalid_table"); return }
		limit := req.Limit
		if limit <= 0 || limit > 200 {
			limit = 50
		}
		offset := req.Offset
		if offset < 0 {
			offset = 0
		}
		res := make([]map[string]any, 0, limit)
        if err := g.Table(req.Table).Limit(limit).Offset(offset).Find(&res).Error; err != nil { response.Fail(c, 1, "query_failed"); return }
		var cols []string
		var dbName string
		if v, ok := c.Request.Context().Value("cfg").(*config.Config); ok && v != nil {
			dbName = v.Database.Database
		}
		if dbName == "" {
			dbName = "lantundata"
		}
        _ = g.Raw("SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION", dbName, req.Table).Scan(&cols).Error
        response.Response(c, http.StatusOK, 0, "ok", gin.H{"columns": cols, "rows": res, "nextOffset": offset + len(res), "table": req.Table})
	}
}
