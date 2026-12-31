package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CaioLeo01/sezzle-calculator-api/internal/application"
	"github.com/CaioLeo01/sezzle-calculator-api/internal/domain"
)

type fakeService struct {
	calculateErr error
	listErr      error
	getErr       error
	calculate    domain.Calculation
	items        []domain.Calculation
	total        int64
	lastLimit    int
	lastOffset   int
}

func (f *fakeService) Calculate(_ context.Context, operation domain.Operation, operands []float64) (domain.Calculation, error) {
	if f.calculateErr != nil {
		return domain.Calculation{}, f.calculateErr
	}
	result, err := domain.Evaluate(operation, operands)
	if err != nil {
		return domain.Calculation{}, err
	}
	if f.calculate.ID == 0 {
		return domain.Calculation{ID: 1, Operation: operation, Operands: operands, Result: result, CreatedAt: time.Date(2026, 12, 31, 1, 2, 3, 0, time.UTC)}, nil
	}
	return f.calculate, nil
}

func (f *fakeService) List(_ context.Context, limit, offset int) ([]domain.Calculation, int64, error) {
	f.lastLimit, f.lastOffset = limit, offset
	return f.items, f.total, f.listErr
}

func (f *fakeService) Get(_ context.Context, id int64) (domain.Calculation, error) {
	if f.getErr != nil {
		return domain.Calculation{}, f.getErr
	}
	return domain.Calculation{ID: id, Operation: domain.Add, Operands: []float64{2, 3}, Result: 5, CreatedAt: time.Date(2026, 12, 31, 1, 2, 3, 0, time.UTC)}, nil
}

type fakeReadiness struct {
	err   error
	calls int
}

func (f *fakeReadiness) PingContext(context.Context) error { f.calls++; return f.err }

func TestCreateCalculation(t *testing.T) {
	service := &fakeService{}
	handler := NewRouter(service, &fakeReadiness{}, []string{"http://localhost:5173"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calculations", strings.NewReader(`{"operation":"add","operands":[2,3]}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Location") != "/api/v1/calculations/1" {
		t.Fatalf("Location = %q", rec.Header().Get("Location"))
	}
	var got domain.Calculation
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Result != 5 || got.Operation != domain.Add {
		t.Fatalf("response = %+v, error = %v", got, err)
	}
}

func TestSecurityHeadersAndLocallyServedSwagger(t *testing.T) {
	handler := NewRouter(&fakeService{}, &fakeReadiness{}, nil)

	apiResponse := httptest.NewRecorder()
	handler.ServeHTTP(apiResponse, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	for header, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	} {
		if got := apiResponse.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}

	swaggerResponse := httptest.NewRecorder()
	handler.ServeHTTP(swaggerResponse, httptest.NewRequest(http.MethodGet, "/swagger/", nil))
	if swaggerResponse.Code != http.StatusOK {
		t.Fatalf("Swagger status = %d", swaggerResponse.Code)
	}
	if strings.Contains(swaggerResponse.Body.String(), "unpkg.com") || !strings.Contains(swaggerResponse.Body.String(), "/swagger/swagger-ui-bundle.js") {
		t.Fatalf("Swagger page is not using local assets")
	}
	if got := swaggerResponse.Header().Get("Content-Security-Policy"); got != swaggerContentSecurityPolicy {
		t.Fatalf("Swagger CSP = %q", got)
	}

	assetResponse := httptest.NewRecorder()
	handler.ServeHTTP(assetResponse, httptest.NewRequest(http.MethodGet, "/swagger/swagger-init.js", nil))
	if assetResponse.Code != http.StatusOK || assetResponse.Header().Get("Content-Type") != "application/javascript; charset=utf-8" {
		t.Fatalf("Swagger asset status/content type = %d/%q", assetResponse.Code, assetResponse.Header().Get("Content-Type"))
	}
}

func TestAPIRateLimitDoesNotTrustForwardedHeadersOrThrottleHealth(t *testing.T) {
	handler := NewRouter(&fakeService{}, &fakeReadiness{}, nil)
	for i := 0; i < int(defaultRateBurst); i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/calculations", strings.NewReader(`{"operation":"add","operands":[2,3]}`))
		req.RemoteAddr = "203.0.113.10:5000"
		req.Header.Set("X-Forwarded-For", "198.51.100."+strconv.Itoa(i+1))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("request %d status = %d; expected burst to allow request", i+1, rec.Code)
		}
	}

	limited := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/calculations", nil)
	request.RemoteAddr = "203.0.113.10:5000"
	request.Header.Set("X-Forwarded-For", "198.51.100.99")
	handler.ServeHTTP(limited, request)
	if limited.Code != http.StatusTooManyRequests || limited.Header().Get("Retry-After") == "" || !strings.Contains(limited.Body.String(), `"rate_limited"`) {
		t.Fatalf("rate limit response = %d, headers = %#v, body = %s", limited.Code, limited.Header(), limited.Body.String())
	}

	health := httptest.NewRecorder()
	healthRequest := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	healthRequest.RemoteAddr = "203.0.113.10:5000"
	handler.ServeHTTP(health, healthRequest)
	if health.Code != http.StatusOK {
		t.Fatalf("health route was rate limited: %d", health.Code)
	}
}

func TestCreateCalculationRejectsMalformedOrInvalidRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"invalid JSON", `{"operation":`, http.StatusBadRequest},
		{"unknown field", `{"operation":"add","operands":[1,2],"extra":true}`, http.StatusBadRequest},
		{"unknown operation", `{"operation":"wat","operands":[1,2]}`, http.StatusBadRequest},
		{"wrong arity", `{"operation":"sqrt","operands":[1,2]}`, http.StatusBadRequest},
		{"zero divisor", `{"operation":"divide","operands":[1,0]}`, http.StatusUnprocessableEntity},
		{"trailing JSON", `{"operation":"add","operands":[1,2]} {}`, http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewRouter(&fakeService{}, &fakeReadiness{}, nil)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/calculations", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d, body = %s; want %d", rec.Code, rec.Body.String(), tt.want)
			}
		})
	}
}

func TestCreateCalculationBodyLimitAndStorageError(t *testing.T) {
	handler := NewRouter(&fakeService{}, &fakeReadiness{}, nil)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/calculations", strings.NewReader(strings.Repeat(" ", maxRequestBody+1)))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("oversized request status = %d, body = %s", rec.Code, rec.Body.String())
	}

	service := &fakeService{calculateErr: errors.New("database credential detail")}
	handler = NewRouter(service, &fakeReadiness{}, nil)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/calculations", strings.NewReader(`{"operation":"add","operands":[1,2]}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "credential") {
		t.Fatalf("storage error response = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestHistoryListAndID(t *testing.T) {
	service := &fakeService{items: []domain.Calculation{{ID: 7, Operation: domain.Add, Operands: []float64{2, 3}, Result: 5}}, total: 1}
	handler := NewRouter(service, &fakeReadiness{}, nil)
	defaultPage := httptest.NewRecorder()
	handler.ServeHTTP(defaultPage, httptest.NewRequest(http.MethodGet, "/api/v1/calculations", nil))
	if defaultPage.Code != http.StatusOK || service.lastLimit != 20 || service.lastOffset != 0 {
		t.Fatalf("default list status = %d, args = %d/%d", defaultPage.Code, service.lastLimit, service.lastOffset)
	}
	var defaultBody map[string]any
	if err := json.Unmarshal(defaultPage.Body.Bytes(), &defaultBody); err != nil {
		t.Fatal(err)
	}
	if _, ok := defaultBody["items"].([]any); !ok {
		t.Fatalf("default items are not an array: %#v", defaultBody["items"])
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/calculations?limit=12&offset=24", nil))
	if rec.Code != http.StatusOK || service.lastLimit != 12 || service.lastOffset != 24 {
		t.Fatalf("list status = %d, args = %d/%d, body = %s", rec.Code, service.lastLimit, service.lastOffset, rec.Body.String())
	}
	var collection struct {
		Items      []domain.Calculation `json:"items"`
		Pagination struct {
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
			Total  int64 `json:"total"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &collection); err != nil || len(collection.Items) != 1 || collection.Pagination.Total != 1 {
		t.Fatalf("list response = %+v, error = %v", collection, err)
	}

	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/calculations/9", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"id":9`) {
		t.Fatalf("get response status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestHistoryErrorsAndPaginationValidation(t *testing.T) {
	service := &fakeService{getErr: application.ErrNotFound}
	handler := NewRouter(service, &fakeReadiness{}, nil)
	for _, path := range []string{"/api/v1/calculations?limit=0", "/api/v1/calculations?offset=-1", "/api/v1/calculations?limit=no", "/api/v1/calculations/not-an-id"} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s status = %d, want 400", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/calculations/10", nil))
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `"code":"not_found"`) {
		t.Fatalf("not found response status = %d, body = %s", rec.Code, rec.Body.String())
	}

	service.getErr = errors.New("database password leaked")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/calculations/10", nil))
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), "password") {
		t.Fatalf("unsafe internal error response = %d %s", rec.Code, rec.Body.String())
	}
}

func TestHealthEndpoints(t *testing.T) {
	readiness := &fakeReadiness{}
	handler := NewRouter(&fakeService{}, readiness, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if rec.Code != http.StatusOK || readiness.calls != 0 {
		t.Fatalf("liveness status = %d, readiness calls = %d", rec.Code, readiness.calls)
	}
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusOK || readiness.calls != 1 {
		t.Fatalf("readiness status = %d, calls = %d", rec.Code, readiness.calls)
	}
	readiness.err = errors.New("db unavailable")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable || strings.Contains(rec.Body.String(), "db unavailable") {
		t.Fatalf("unhealthy readiness = %d %s", rec.Code, rec.Body.String())
	}
}

func TestCORSAndSwagger(t *testing.T) {
	allowedOrigins := []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
		"http://localhost:4173",
		"http://127.0.0.1:4173",
	}
	handler := NewRouter(&fakeService{}, &fakeReadiness{}, allowedOrigins)
	for _, origin := range allowedOrigins {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/calculations", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != origin {
			t.Errorf("CORS preflight for %s = %d, headers = %#v", origin, rec.Code, rec.Header())
		}
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/api/v1/calculations", nil)
	req.Header.Set("Origin", "https://untrusted.example")
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("untrusted CORS preflight = %d, headers = %#v", rec.Code, rec.Header())
	}
	req = httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/swagger/swagger-ui-bundle.js") {
		t.Fatalf("Swagger UI status = %d, body = %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/swagger/openapi.json", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "/health/ready") {
		t.Fatalf("OpenAPI status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var specification struct {
		Servers []struct {
			URL string `json:"url"`
		} `json:"servers"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &specification); err != nil {
		t.Fatalf("decode OpenAPI document: %v", err)
	}
	if len(specification.Servers) != 1 || specification.Servers[0].URL != "/" {
		t.Fatalf("OpenAPI servers = %#v, want one relative server at /", specification.Servers)
	}
}
