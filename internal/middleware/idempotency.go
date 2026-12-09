package middleware

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type cachedResponse struct {
	status  int
	header  http.Header
	body    []byte
	expires time.Time
}

type idempotencyStore struct {
	mu       sync.Mutex
	entries  map[string]cachedResponse
	inFlight map[string]chan struct{}
	ttl      time.Duration
}

func Idempotency(ttl time.Duration) gin.HandlerFunc {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	store := &idempotencyStore{
		entries:  make(map[string]cachedResponse),
		inFlight: make(map[string]chan struct{}),
		ttl:      ttl,
	}

	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch:
		default:
			c.Next()
			return
		}

		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"error": "idempotency_key_required",
			})
			return
		}

		// Scope keys by authenticated user when available, otherwise by client IP.
		scope := c.GetString(UserIDKey)
		if scope == "" {
			scope = c.ClientIP()
		}
		key = scope + ":" + key

		store.mu.Lock()
		if cached, ok := store.entries[key]; ok && time.Now().Before(cached.expires) {
			store.mu.Unlock()
			copyHeaders(c.Writer.Header(), cached.header)
			c.Data(cached.status, cached.header.Get("Content-Type"), cached.body)
			return
		}
		if wait, ok := store.inFlight[key]; ok {
			store.mu.Unlock()
			select {
			case <-wait:
				c.AbortWithStatusJSON(http.StatusConflict, gin.H{
					"error": "duplicate_request_in_progress_or_completed",
				})
			case <-c.Request.Context().Done():
				c.Abort()
			}
			return
		}

		done := make(chan struct{})
		store.inFlight[key] = done
		store.mu.Unlock()

		recorder := &responseRecorder{
			ResponseWriter: c.Writer,
			body:           bytes.NewBuffer(nil),
			header:         make(http.Header),
		}
		c.Writer = recorder
		c.Next()
		recorder.finalize()

		// Cache successful responses only. Errors can be retried by the client.
		if recorder.status >= 200 && recorder.status < 300 {
			store.mu.Lock()
			store.entries[key] = cachedResponse{
				status:  recorder.status,
				header:  recorder.header.Clone(),
				body:    append([]byte(nil), recorder.body.Bytes()...),
				expires: time.Now().Add(store.ttl),
			}
			store.mu.Unlock()
		}

		store.mu.Lock()
		delete(store.inFlight, key)
		close(done)
		store.mu.Unlock()
	}
}

type responseRecorder struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	header http.Header
	status int
}

func (w *responseRecorder) Header() http.Header {
	return w.header
}

func (w *responseRecorder) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
}

func (w *responseRecorder) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	_, _ = w.body.Write(data)
	return len(data), nil
}

func (w *responseRecorder) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func (w *responseRecorder) WriteHeaderNow() {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	copyHeaders(w.ResponseWriter.Header(), w.header)
	w.ResponseWriter.WriteHeader(w.status)
}

func (w *responseRecorder) Flush() {
	w.WriteHeaderNow()
	if flusher, ok := w.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (w *responseRecorder) CloseNotify() <-chan bool {
	if notifier, ok := w.ResponseWriter.(http.CloseNotifier); ok {
		return notifier.CloseNotify()
	}
	ch := make(chan bool)
	return ch
}

func (w *responseRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hijacker, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, http.ErrNotSupported
	}
	return hijacker.Hijack()
}

func (w *responseRecorder) finalize() {
	w.WriteHeaderNow()
	_, _ = io.Copy(w.ResponseWriter, w.body)
}

func copyHeaders(dst, src http.Header) {
	for key, values := range src {
		dst.Del(key)
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}
