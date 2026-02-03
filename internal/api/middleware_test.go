package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func TestMaxBodySize(t *testing.T) {
	r := gin.New()
	r.Use(MaxBodySize(100))
	r.POST("/test", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusOK)
	})

	tests := []struct {
		name string
		n    int
		want int
	}{
		{"within limit", 100, http.StatusOK},
		{"over limit", 101, http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := bytes.Repeat([]byte("a"), tt.n)
			req := httptest.NewRequest("POST", "/test", bytes.NewBuffer(body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Fatalf("status=%d want=%d", w.Code, tt.want)
			}
		})
	}
}

func TestConcurrencyLimit_LimitsAndSetsRetryAfter(t *testing.T) {
	const limit = 2
	const total = 5

	r := gin.New()
	r.Use(ConcurrencyLimit(limit))

	entered := make(chan struct{}, limit)
	started := make(chan struct{}, total)
	block := make(chan struct{})

	r.GET("/slow", func(c *gin.Context) {
		entered <- struct{}{}
		<-block
		c.Status(http.StatusOK)
	})

	type res struct {
		code       int
		retryAfter string
	}
	results := make(chan res, total)

	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			started <- struct{}{}
			req := httptest.NewRequest("GET", "/slow", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			results <- res{code: w.Code, retryAfter: w.Header().Get("Retry-After")}
		}()
	}

	// wait for all goroutines to start before proceeding
	for i := 0; i < total; i++ {
		<-started
	}

	// give goroutines time to execute the middleware and attempt semaphore acquisition
	time.Sleep(10 * time.Millisecond)

	// wait until semaphore is full (exactly 'limit' requests entered handler)
	for i := 0; i < limit; i++ {
		<-entered
	}

	// allow the in-flight requests to finish
	close(block)

	wg.Wait()
	close(results)

	var ok, rejected int
	var retryAfterSeen bool

	for r := range results {
		switch r.code {
		case http.StatusOK:
			ok++
		case http.StatusTooManyRequests:
			rejected++
			if r.retryAfter == "1" {
				retryAfterSeen = true
			}
		default:
			t.Fatalf("unexpected status: %d", r.code)
		}
	}

	if ok != limit {
		t.Fatalf("ok=%d want=%d", ok, limit)
	}
	if rejected != total-limit {
		t.Fatalf("rejected=%d want=%d", rejected, total-limit)
	}
	if !retryAfterSeen {
		t.Fatalf("expected Retry-After=1 on at least one 429 response")
	}
}

func TestConcurrencyLimit_NoOpWhenLimitNonPositive(t *testing.T) {
	tests := []struct {
		name  string
		limit int
	}{
		{"zero", 0},
		{"negative", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(ConcurrencyLimit(tt.limit))
			r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest("GET", "/ok", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("status=%d want=%d", w.Code, http.StatusOK)
			}
		})
	}
}
