package response

import (
	"math"

	"github.com/gin-gonic/gin"
)

func Success(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"data":        data,
	})
}

func SuccessPagination(c *gin.Context, statusCode int, message string, data interface{}, limit, offset, total int) {
	c.JSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"data":        data,
		"pagination": gin.H{
			"limit":       limit,
			"offset":      offset,
			"total_data":  total,
			"total_pages": int(math.Ceil(float64(total) / float64(limit))),
		},
	})
}

func Error(c *gin.Context, statusCode int, message string, err string) {
	c.AbortWithStatusJSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"error":       err,
	})
}
