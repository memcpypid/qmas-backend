package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		status := c.Writer.Status()
		color := statusColor(status)
		fmt.Printf("[GW] %s%d%s  %s  %-7s %s\n",
			color, status, "\033[0m",
			latency.Round(time.Millisecond),
			c.Request.Method,
			c.Request.URL.Path,
		)
	}
}

func statusColor(code int) string {
	switch {
	case code >= 500:
		return "\033[31m" // red
	case code >= 400:
		return "\033[33m" // yellow
	case code >= 300:
		return "\033[36m" // cyan
	default:
		return "\033[32m" // green
	}
}
