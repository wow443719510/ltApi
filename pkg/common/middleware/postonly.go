package middleware

import "github.com/gin-gonic/gin"

func PostOnly() gin.HandlerFunc {
    return func(c *gin.Context) {
        m := c.Request.Method
        if m != "POST" && m != "OPTIONS" {
            c.AbortWithStatusJSON(405, gin.H{"code": 405, "message": "method_not_allowed"})
            return
        }
        c.Next()
    }
}

