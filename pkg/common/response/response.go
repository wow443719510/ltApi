package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Resp[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

type PageData[T any] struct {
	List       []T   `json:"list"`
	Total      int64 `json:"total"`
	NextOffset int   `json:"nextOffset"`
}

type PageRes struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
}

// Deprecated helpers removed in favor of Response/Success/Fail/ResponseEmptyData

func Response(ctx *gin.Context, httpStatus int, code int, msg string, data interface{}) {
	ctx.JSON(httpStatus, gin.H{"code": code, "message": msg, "data": data})
	ctx.Abort()
}

func ResponseEmptyData(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": []int{}})
	ctx.Abort()
}

func Success(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok"})
	ctx.Abort()
}

func Fail(ctx *gin.Context, code int, msg string) {
	ctx.JSON(http.StatusOK, gin.H{"code": code, "message": msg})
	ctx.Abort()
}
