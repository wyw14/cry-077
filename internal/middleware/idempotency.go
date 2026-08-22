package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type idempotencyEntry struct {
	hash      string
	status    int
	header    http.Header
	body      []byte
	complete  chan struct{}
	expiresAt time.Time
}

type IdempotencyStore struct {
	mu      sync.Mutex
	entries map[string]*idempotencyEntry
	ttl     time.Duration
}

func NewIdempotencyStore(ttl time.Duration) *IdempotencyStore {
	return &IdempotencyStore{entries: make(map[string]*idempotencyEntry), ttl: ttl}
}

func (s *IdempotencyStore) Middleware(required bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead || c.Request.Method == http.MethodOptions {
			c.Next()
			return
		}
		key := strings.TrimSpace(c.GetHeader("Idempotency-Key"))
		if key == "" {
			if required {
				c.AbortWithStatusJSON(http.StatusBadRequest, errorPayload(c, "IDEMPOTENCY_KEY_REQUIRED", "写操作必须提供 Idempotency-Key"))
				return
			}
			c.Next()
			return
		}
		if len(key) > 128 {
			c.AbortWithStatusJSON(http.StatusBadRequest, errorPayload(c, "IDEMPOTENCY_KEY_INVALID", "Idempotency-Key 过长"))
			return
		}
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, errorPayload(c, "REQUEST_BODY_INVALID", "无法读取请求体"))
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewReader(body))
		digest := sha256.Sum256(append([]byte(c.Request.Method+" "+c.FullPath()+"\n"), body...))
		hash := hex.EncodeToString(digest[:])
		scope := c.GetHeader("X-Actor-ID") + ":" + c.Request.Method + ":" + c.FullPath() + ":" + key
		entry, owner, conflict := s.acquire(scope, hash, time.Now())
		if conflict {
			c.AbortWithStatusJSON(http.StatusConflict, errorPayload(c, "IDEMPOTENCY_CONFLICT", "同一幂等键对应了不同请求"))
			return
		}
		if !owner {
			select {
			case <-entry.complete:
				for name, values := range entry.header {
					for _, value := range values {
						c.Writer.Header().Add(name, value)
					}
				}
				c.Writer.WriteHeader(entry.status)
				_, _ = c.Writer.Write(entry.body)
				c.Abort()
				return
			case <-c.Request.Context().Done():
				c.AbortWithStatusJSON(http.StatusGatewayTimeout, errorPayload(c, "IDEMPOTENCY_WAIT_CANCELLED", "等待原请求结果时已取消"))
				return
			}
		}
		capture := &captureWriter{ResponseWriter: c.Writer, body: &bytes.Buffer{}}
		c.Writer = capture
		c.Next()
		s.complete(scope, entry, capture.Status(), capture.Header(), capture.body.Bytes())
	}
}

func (s *IdempotencyStore) acquire(scope, hash string, now time.Time) (*idempotencyEntry, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, entry := range s.entries {
		if now.After(entry.expiresAt) {
			delete(s.entries, key)
		}
	}
	if existing, ok := s.entries[scope]; ok {
		return existing, false, existing.hash != hash
	}
	entry := &idempotencyEntry{hash: hash, complete: make(chan struct{}), expiresAt: now.Add(s.ttl)}
	s.entries[scope] = entry
	return entry, true, false
}

func (s *IdempotencyStore) complete(scope string, entry *idempotencyEntry, status int, header http.Header, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.entries[scope]
	if !ok || current != entry {
		return
	}
	entry.status = status
	entry.header = header.Clone()
	entry.body = append([]byte(nil), body...)
	close(entry.complete)
}

type captureWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *captureWriter) Write(data []byte) (int, error) {
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

func (w *captureWriter) WriteString(value string) (int, error) {
	w.body.WriteString(value)
	return w.ResponseWriter.WriteString(value)
}

func errorPayload(c *gin.Context, code, message string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": message, "fields": []any{}, "request_id": RequestID(c.Request.Context())}}
}
