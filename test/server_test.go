package test

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"ratelimiter/server/handlers"
	"ratelimiter/server/ratelimiters"
	"testing"
	"time"

	"ratelimiter/model"
)

func TestNewRateLimiter(t *testing.T) {
	mockDB := NewMockDatabase()
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 100,
		Database:          mockDB,
	}
	rl, err := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)
	if err != nil {
		t.Errorf("Failed to create rate limiter: %v", err)
	}

	if rl == nil {
		t.Error("Expected rate limiter to be created")
	}
}

func TestNewProxy(t *testing.T) {
	targetURL, _ := url.Parse("http://localhost:9001")
	proxy := handlers.NewProxy(targetURL)

	if proxy == nil {
		t.Error("Expected proxy to be created, got nil")
	}
}

func TestConcurrentProxyRequests(t *testing.T) {
	requestCount := 0
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendURL, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	mockDB := NewMockDatabase()
	mockDB.SaveUser(&model.User{UserName: "manuel", RemainingTokens: 10, PreviousRequestTime: time.Now()})
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 100,
		Database:          mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)

	handler := handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/keys/{key}", rl)

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/manuel/keys/1", nil)
		req.SetPathValue("username", "manuel")
		rr := httptest.NewRecorder()
		handler(rr, req)
	}

	if requestCount != 10 {
		t.Errorf("Expected 10 requests to backend, got %d", requestCount)
	}
}

func TestRateLimitingBlocksExcessRequests(t *testing.T) {
	successCount := 0
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		successCount++
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendURL, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	mockDB := NewMockDatabase()
	mockDB.SaveUser(&model.User{UserName: "limited_user", RemainingTokens: 5, PreviousRequestTime: time.Now()})
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 100,
		Database:          mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)

	handler := handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/keys/{key}", rl)

	rateLimitedCount := 0

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/limited_user/keys/1", nil)
		req.SetPathValue("username", "limited_user")
		rr := httptest.NewRecorder()
		handler(rr, req)

		if rr.Code == http.StatusTooManyRequests {
			rateLimitedCount++
		}
	}

	if successCount != 5 {
		t.Errorf("Expected 5 successful requests to backend, got %d", successCount)
	}
	if rateLimitedCount != 5 {
		t.Errorf("Expected 5 rate-limited requests (429), got %d", rateLimitedCount)
	}
}

func TestRateLimitingUserNotFound(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendURL, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	mockDB := NewMockDatabase()
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 100,
		Database:          mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)

	handler := handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/keys/{key}", rl)

	req := httptest.NewRequest(http.MethodGet, "/v1/unknown_user/keys/1", nil)
	req.SetPathValue("username", "unknown_user")
	rr := httptest.NewRecorder()
	handler(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected 404 Not Found for unknown user, got %d", rr.Code)
	}
}

func TestTokenDecrementOnRequest(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendURL, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	mockDB := NewMockDatabase()
	initialTokens := 10
	mockDB.SaveUser(&model.User{UserName: "decrement_user", RemainingTokens: initialTokens, PreviousRequestTime: time.Now()})
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 100,
		Database:          mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)

	handler := handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/keys/{key}", rl)

	// Make 3 requests
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/decrement_user/keys/1", nil)
		req.SetPathValue("username", "decrement_user")
		rr := httptest.NewRecorder()
		handler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Request %d: Expected 200 OK, got %d", i+1, rr.Code)
		}
	}

	user, _ := mockDB.GetUser("decrement_user")
	expectedTokens := initialTokens - 3
	if user.GetRemainingTokens() != expectedTokens {
		t.Errorf("Expected %d tokens after 3 requests, got %d", expectedTokens, user.GetRemainingTokens())
	}
}

func BenchmarkCreateUser(b *testing.B) {
	now := time.Now()
	for i := 0; i < b.N; i++ {
		model.CreateUser("benchmark_user", 100, now)
	}
}

func BenchmarkUserToString(b *testing.B) {
	user := model.CreateUser("benchmark_user", 100, time.Now())
	for i := 0; i < b.N; i++ {
		user.UserToString()
	}
}

func BenchmarkNewRateLimiter(b *testing.B) {
	mockDB := NewMockDatabase()
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 100,
		Database:          mockDB,
	}
	for i := 0; i < b.N; i++ {
		ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)
	}
}

func BenchmarkMockDatabaseOperations(b *testing.B) {
	mockDB := NewMockDatabase()
	user := model.CreateUser("benchmark_user", 100, time.Now())

	b.Run("SaveUser", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			mockDB.SaveUser(&user)
		}
	})

	b.Run("GetUser", func(b *testing.B) {
		mockDB.SaveUser(&user)
		for i := 0; i < b.N; i++ {
			mockDB.GetUser("benchmark_user")
		}
	})
}

func BenchmarkProxyHandler(b *testing.B) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer backend.Close()

	backendURL, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	mockDB := NewMockDatabase()
	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: 2,
		Database:          mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)

	handler := handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/keys/{key}", rl)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/manuel/keys/help", nil)
		rr := httptest.NewRecorder()
		handler(rr, req)
	}
}
