package response

import "github.com/gin-gonic/gin"

type Resp[T any] struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Data    T      `json:"data,omitempty"`
}

type PageData[T any] struct {
    List      []T   `json:"list"`
    Total     int64 `json:"total"`
    NextOffset int  `json:"nextOffset"`
}

func OK[T any](c *gin.Context, data T) {
    c.JSON(200, Resp[T]{Code: 0, Message: "ok", Data: data})
}

func OKMsg(c *gin.Context, msg string) {
    c.JSON(200, Resp[struct{}]{Code: 0, Message: msg})
}

func Error(c *gin.Context, code int, msg string) {
    c.JSON(200, Resp[struct{}]{Code: code, Message: msg})
}

