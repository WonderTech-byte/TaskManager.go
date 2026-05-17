package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startedAt := time.Now()

		c.Next()

		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		log.Printf(
			"%s %s %d %s ip=%s",
			c.Request.Method,
			path,
			c.Writer.Status(),
			time.Since(startedAt).Round(time.Millisecond),
			c.ClientIP(),
		)
	}
}
