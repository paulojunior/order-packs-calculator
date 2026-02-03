package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxItemsLimit is the maximum allowed value for items in a request.
const MaxItemsLimit = 1_000_000

// MaxBodySize limits the request body size.
func MaxBodySize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// ConcurrencyLimit limits concurrent requests using a semaphore.
// Returns 429 Too Many Requests with Retry-After header when limit is exceeded.
// If limit <= 0, the middleware is a no-op (allows all requests).
func ConcurrencyLimit(limit int) gin.HandlerFunc {
	if limit <= 0 {
		return func(c *gin.Context) { c.Next() }
	}

	sem := make(chan struct{}, limit)
	return func(c *gin.Context) {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			c.Next()
		default:
			c.Header("Retry-After", "1")
			c.AbortWithStatusJSON(http.StatusTooManyRequests, ErrorResponse{
				Error: "too many requests, try again later",
			})
		}
	}
}
