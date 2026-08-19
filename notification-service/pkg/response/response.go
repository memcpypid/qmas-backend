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
	totalPages := int(math.Ceil(float64(total) / float64(limit)))
	c.JSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"data":        data,
		"pagination": gin.H{
			"limit":       limit,
			"offset":      offset,
			"total_data":  total,
			"total_pages": totalPages,
		},
	})
}

func Error(c *gin.Context, statusCode int, message string, errMsg string) {
	c.AbortWithStatusJSON(statusCode, gin.H{
		"status_code": statusCode,
		"message":     message,
		"error":       errMsg,
	})
}
