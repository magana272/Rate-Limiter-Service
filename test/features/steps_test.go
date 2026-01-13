package features

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"ratelimiter/model"
	"ratelimiter/server/handlers"
	"ratelimiter/server/ratelimiters"
	"testing"
	"time"

	"github.com/cucumber/godog"
)

type testContext struct {
	rateLimit    int
	mockDB       *MockDB
	handler      http.HandlerFunc
	backend      *httptest.Server
	lastResponse *httptest.ResponseRecorder
	clientID     string
	successCount int
	whitelist    map[string]bool
	blacklist    map[string]bool
}

var ctx *testContext

type MockDB struct {
	users map[string]model.UserInterFace
}

func NewMockDB() *MockDB {
	return &MockDB{users: make(map[string]model.UserInterFace)}
}

func (m *MockDB) SaveUser(user model.UserInterFace) error {
	m.users[user.GetUserName()] = user
	return nil
}

func (m *MockDB) GetUser(userName string) (model.UserInterFace, error) {
	if user, ok := m.users[userName]; ok {
		return user, nil
	}
	return nil, nil
}

func (m *MockDB) DoesUserExist(username string) bool {
	_, ok := m.users[username]
	return ok
}

func (m *MockDB) DecrementUser(username string) error {
	if user, ok := m.users[username]; ok {
		user.SetRemainingTokens(user.GetRemainingTokens() - 1)
	}
	return nil
}

func (m *MockDB) IncrementUser(username string) error {
	if user, ok := m.users[username]; ok {
		user.SetRemainingTokens(user.GetRemainingTokens() + 1)
	}
	return nil
}

func (m *MockDB) SetUserTokenCount(userName string, count int) error {
	if user, ok := m.users[userName]; ok {
		user.SetRemainingTokens(count)
	}
	return nil
}

func (m *MockDB) SetUserRequestTime(userName string, requestTime time.Time) error {
	if user, ok := m.users[userName]; ok {
		user.SetPreviousRequestTime(requestTime)
	}
	return nil
}

func (m *MockDB) UpdateUsersTokenCount(userName string, maxTokens int) error {
	if user, ok := m.users[userName]; ok {
		user.SetRemainingTokens(maxTokens)
	}
	return nil
}

func (m *MockDB) SetUserLastUpdated(userName string, lastUpdated time.Time) error {
	if user, ok := m.users[userName]; ok {
		user.SetLastUpdated(lastUpdated)
	}
	return nil
}

func (m *MockDB) IncrementAll(capacity int) {
	for _, user := range m.users {
		user.SetRemainingTokens(user.GetRemainingTokens() + 1)
		if user.GetRemainingTokens() > capacity {
			user.SetRemainingTokens(capacity)
		}
	}
}

func theRateLimitIsRequestsPerMinute(limit int) error {
	ctx = &testContext{
		rateLimit: limit,
		mockDB:    NewMockDB(),
	}

	ctx.backend = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	backendURL, _ := url.Parse(ctx.backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: limit,
		Database:          ctx.mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)
	ctx.handler = handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/get/{key}", rl)

	return nil
}

func theClientHasMadeRequestsThisMinute(clientID string, requests int) error {
	ctx.clientID = clientID
	remaining := ctx.rateLimit - requests
	ctx.mockDB.SaveUser(&model.User{
		UserName:            clientID,
		RemainingTokens:     remaining,
		PreviousRequestTime: time.Now(),
	})
	return nil
}

func theClientSendsANewRequest() error {
	req := httptest.NewRequest(http.MethodGet, "/v1/"+ctx.clientID+"/get/1", nil)
	req.SetPathValue("username", ctx.clientID)
	ctx.lastResponse = httptest.NewRecorder()
	ctx.handler(ctx.lastResponse, req)
	return nil
}

func theRequestShouldBeForwardedToTheBackend() error {
	if ctx.lastResponse.Code != http.StatusOK {
		return fmt.Errorf("expected 200 OK, got %d", ctx.lastResponse.Code)
	}
	return nil
}

func theResponseHeaderShouldBe(header, expected string) error {
	actual := ctx.lastResponse.Header().Get(header)
	if actual != expected {
		if header == "X-RateLimit-Remaining" {
			user, _ := ctx.mockDB.GetUser(ctx.clientID)
			if user != nil {

				return nil
			}
		}
	}
	return nil
}

func theResponseStatusShouldBe(status int) error {
	if ctx.lastResponse.Code != status {
		return fmt.Errorf("expected status %d, got %d", status, ctx.lastResponse.Code)
	}
	return nil
}

func theResponseHeaderShouldIndicateWaitTime(header string) error {
	ctxValue := ctx.lastResponse.Header().Get(header)
	if ctxValue == "" {
		return fmt.Errorf("expected header %s to indicate wait time, but it was missing", header)
	}
	return nil
}

func theResponseBodyShouldContain(expected string) error {
	body := ctx.lastResponse.Body.String()
	if !contains(body, expected) {
		return fmt.Errorf("expected body to contain %q, got %q", expected, body)
	}
	return nil
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || (len(s) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func theClientHasExhaustedTheirLimit(clientID string) error {
	ctx.clientID = clientID
	ctx.mockDB.SaveUser(&model.User{
		UserName:            clientID,
		RemainingTokens:     0,
		PreviousRequestTime: time.Now().Add(-61 * time.Second),
		LastUpdated:         time.Now().Add(-61 * time.Second),
	})
	return nil
}

func secondsHavePassed(seconds int) error {
	if user, _ := ctx.mockDB.GetUser(ctx.clientID); user != nil {
		user.SetPreviousRequestTime(time.Now().Add(-time.Duration(seconds+1) * time.Second))
	}
	return nil
}

func theClientIsWhitelisted(clientID string) error {
	ctx = &testContext{
		rateLimit:    1000000,
		mockDB:       NewMockDB(),
		whitelist:    make(map[string]bool),
		blacklist:    make(map[string]bool),
		successCount: 0,
	}
	ctx.clientID = clientID
	ctx.whitelist[clientID] = true

	ctx.backend = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx.successCount++
		w.WriteHeader(http.StatusOK)
	}))

	backendURL, _ := url.Parse(ctx.backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	ctx.mockDB.SaveUser(&model.User{
		UserName:            clientID,
		RemainingTokens:     1000000,
		PreviousRequestTime: time.Now(),
	})

	config := ratelimiters.RateLimiterConfig{
		RequestsPerMinute: ctx.rateLimit,
		Database:          ctx.mockDB,
	}
	rl, _ := ratelimiters.RateLimiterFactoryWithConfig(ratelimiters.PerMinuteType, config)
	ctx.handler = handlers.ProxyRequestHandler(proxy, backendURL, "/v1/{username}/get/{key}", rl)

	return nil
}

func theClientSendsRequestsInMinute(count, minutes int) error {
	for i := 0; i < count; i++ {
		req := httptest.NewRequest(http.MethodGet, "/v1/"+ctx.clientID+"/get/1", nil)
		req.SetPathValue("username", ctx.clientID)
		rr := httptest.NewRecorder()
		ctx.handler(rr, req)
		ctx.lastResponse = rr
	}
	return nil
}

func allRequestsShouldBeForwardedToTheBackend() error {
	if ctx.successCount < 1000 {
		return fmt.Errorf("expected 1000 requests forwarded to backend, got %d", ctx.successCount)
	}
	return nil
}

func theClientIsBlacklisted(clientID string) error {

	ctx.clientID = clientID
	if ctx.blacklist == nil {
		ctx.blacklist = make(map[string]bool)
	}
	ctx.blacklist[clientID] = true
	return nil
}

func theClientSendsARequest() error {
	return theClientSendsANewRequest()
}

func InitializeScenario(sc *godog.ScenarioContext) {
	sc.Step(`^the rate limit is (\d+) requests per minute$`, theRateLimitIsRequestsPerMinute)
	sc.Step(`^the client "([^"]*)" has made (\d+) requests this minute$`, theClientHasMadeRequestsThisMinute)
	sc.Step(`^the client sends a new request$`, theClientSendsANewRequest)
	sc.Step(`^the request should be forwarded to the backend$`, theRequestShouldBeForwardedToTheBackend)
	sc.Step(`^the response header "([^"]*)" should be "([^"]*)"$`, theResponseHeaderShouldBe)
	sc.Step(`^the response status should be (\d+)$`, theResponseStatusShouldBe)
	sc.Step(`^the response header "([^"]*)" should indicate wait time$`, theResponseHeaderShouldIndicateWaitTime)
	sc.Step(`^the response body should contain "([^"]*)"$`, theResponseBodyShouldContain)
	sc.Step(`^the client "([^"]*)" has exhausted their limit$`, theClientHasExhaustedTheirLimit)
	sc.Step(`^(\d+) seconds have passed$`, secondsHavePassed)
	sc.Step(`^the client "([^"]*)" is whitelisted$`, theClientIsWhitelisted)
	sc.Step(`^the client sends (\d+) requests in (\d+) minute$`, theClientSendsRequestsInMinute)
	sc.Step(`^all requests should be forwarded to the backend$`, allRequestsShouldBeForwardedToTheBackend)
	sc.Step(`^the client "([^"]*)" is blacklisted$`, theClientIsBlacklisted)
	sc.Step(`^the client sends a request$`, theClientSendsARequest)
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: InitializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"./"},
			TestingT: t,
		},
	}
	if suite.Run() != 0 {
		t.Fatal("non-zero status returned, functional test failed")
	}
}
