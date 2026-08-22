package httptransport

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wyw14/cry-077/internal/domain"
	"github.com/wyw14/cry-077/internal/platform"
	"github.com/wyw14/cry-077/internal/repository/memory"
	"github.com/wyw14/cry-077/internal/service"
	"go.uber.org/zap"
)

func testRouter(t *testing.T) http.Handler {
	t.Helper()
	repository := memory.New()
	clock := platform.FixedUTC(time.Date(2026, 8, 22, 8, 0, 0, 0, time.UTC))
	notifier := platform.NewLocalNotifier()
	files, err := platform.NewLocalFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	handler := NewHandler(
		service.NewGlyphService(repository, platform.NewLocalSearchIndexer(), clock),
		service.NewAnnotationService(repository, notifier, clock),
		service.NewReviewService(repository, notifier, clock),
		service.NewHistoryService(repository, clock),
		service.NewSearchService(repository),
		service.NewProjectService(repository, notifier, clock),
		service.NewExportService(repository, files, platform.LocalExportEncoder{}, clock),
	)
	return NewRouter(handler, zap.NewNop(), RouterConfig{AllowedOrigins: []string{"http://localhost:5173"}, RequestTimeout: time.Second, Ready: func() bool { return true }})
}

func apiRequest(method, path, body string) *http.Request {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Actor-ID", "usr_author")
	request.Header.Set("X-Actor-Role", "researcher")
	request.Header.Set("X-Project-IDs", "prj_oracle")
	return request
}

func errorCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()
	var payload struct {
		Error struct {
			Code      string `json:"code"`
			RequestID string `json:"request_id"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Error.RequestID == "" {
		t.Fatal("error response must contain request_id")
	}
	return payload.Error.Code
}

func TestRouterRequiresActorIdempotencyAndValidFields(t *testing.T) {
	router := testRouter(t)

	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/glyphs/search", nil))
	if unauthorized.Code != http.StatusUnauthorized || errorCode(t, unauthorized) != "AUTH_REQUIRED" {
		t.Fatalf("unexpected auth response: %d %s", unauthorized.Code, unauthorized.Body.String())
	}

	missingKey := httptest.NewRecorder()
	router.ServeHTTP(missingKey, apiRequest(http.MethodPost, "/api/v1/glyphs", `{}`))
	if missingKey.Code != http.StatusBadRequest || errorCode(t, missingKey) != "IDEMPOTENCY_KEY_REQUIRED" {
		t.Fatalf("unexpected idempotency response: %d %s", missingKey.Code, missingKey.Body.String())
	}

	invalid := apiRequest(http.MethodPost, "/api/v1/glyphs", `{"project_id":"prj_oracle","canonical":"","script":"甲骨文"}`)
	invalid.Header.Set("Idempotency-Key", "invalid-glyph")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, invalid)
	if response.Code != http.StatusBadRequest || errorCode(t, response) != "VALIDATION_FAILED" || !strings.Contains(response.Body.String(), "Canonical") {
		t.Fatalf("unexpected validation response: %d %s", response.Code, response.Body.String())
	}
}

func TestRouterEnforcesProjectPermissionAndReplaysIdempotentWrite(t *testing.T) {
	router := testRouter(t)
	forbidden := apiRequest(http.MethodPost, "/api/v1/glyphs", `{"project_id":"prj_other","canonical":"貞","script":"甲骨文"}`)
	forbidden.Header.Set("Idempotency-Key", "forbidden-glyph")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, forbidden)
	if response.Code != http.StatusForbidden || errorCode(t, response) != "FORBIDDEN" {
		t.Fatalf("unexpected permission response: %d %s", response.Code, response.Body.String())
	}

	body := `{"project_id":"prj_oracle","canonical":"貞","script":"甲骨文","era":"武丁时期","sources":[{"title":"合集","shelfmark":"6057 正","reliability":"high","copyright":"研究引用需注明出处"}]}`
	var responses [2]*httptest.ResponseRecorder
	var wg sync.WaitGroup
	var ready atomic.Int32
	start := make(chan struct{})
	for index := range responses {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			request := apiRequest(http.MethodPost, "/api/v1/glyphs", body)
			request.Header.Set("Idempotency-Key", "create-glyph-once")
			responses[index] = httptest.NewRecorder()
			ready.Add(1)
			<-start
			router.ServeHTTP(responses[index], request)
		}(index)
	}
	for ready.Load() != 2 {
		time.Sleep(time.Millisecond)
	}
	close(start)
	wg.Wait()
	if responses[0].Code != http.StatusCreated || responses[1].Code != http.StatusCreated || !bytes.Equal(responses[0].Body.Bytes(), responses[1].Body.Bytes()) {
		t.Fatalf("idempotent responses differ: first=%d %s second=%d %s", responses[0].Code, responses[0].Body.String(), responses[1].Code, responses[1].Body.String())
	}
	var payload struct {
		Data domain.Glyph `json:"data"`
	}
	if err := json.Unmarshal(responses[0].Body.Bytes(), &payload); err != nil || payload.Data.ID == "" {
		t.Fatalf("created glyph response invalid: %v %s", err, responses[0].Body.String())
	}
}
