package integrations

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	pinaka "github.com/pinaka-engineering/pinaka-go"
	"github.com/pinaka-engineering/pinaka-go/capture"
)

// GinMiddleware returns a Gin middleware that automatically captures panics
// and any errors added via c.Error(). Register once with router.Use(integrations.GinMiddleware()).
func GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		defer func() {
			if v := recover(); v != nil {
				pinaka.CaptureError(fmt.Errorf("%v", v), capture.ErrorOptions{
					Handled: false,
					Request: &capture.RequestContext{
						Method:     c.Request.Method,
						Path:       c.FullPath(),
						StatusCode: http.StatusInternalServerError,
						DurationMs: time.Since(start).Milliseconds(),
					},
					StackTrace: string(debug.Stack()),
				})
				c.AbortWithStatus(500)
			}
		}()

		c.Next()

		// capture non-panic errors added via c.Error()
		for _, ginErr := range c.Errors {
			pinaka.CaptureError(ginErr.Err, capture.ErrorOptions{
				Handled: true,
				Request: &capture.RequestContext{
					Method:     c.Request.Method,
					Path:       c.FullPath(),
					StatusCode: c.Writer.Status(),
					DurationMs: time.Since(start).Milliseconds(),
				},
			})
		}
	}
}
