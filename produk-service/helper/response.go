package helper

import (
	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"data":        data,
	})
}

func Error(c *gin.Context, statusCode int, message string, error string) {
	c.AbortWithStatusJSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"error":       error,
	})
}
