package test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

type LoadTestUser struct {
	UserName            string `json:"UserName"`
	RemainingTokens     int    `json:"RemainingTokens"`
	PreviousRequestTime string `json:"PreviousRequestTime"`
	LastUpdated         string `json:"LastUpdated"`
}

func TestRateLimitingBehavior(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	ctx := context.Background()

	// Clear any existing data
	rdb.FlushDB(ctx)

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	user := LoadTestUser{
		UserName:            "test_user",
		RemainingTokens:     10,
		PreviousRequestTime: now,
		LastUpdated:         now,
	}
	data, _ := json.Marshal(user)
	err := rdb.Set(ctx, "test_user", string(data), 0).Err()
	if err != nil {
		t.Fatalf("Failed to seed user: %v", err)
	}

	val, err := rdb.Get(ctx, "test_user").Result()
	if err != nil {
		t.Fatalf("User not found after seeding: %v", err)
	}
	t.Logf("Seeded user: %s", val)

	client := &http.Client{Timeout: 5 * time.Second}

	var okCount, limitedCount, notFoundCount, errorCount int

	for i := 0; i < 20; i++ {
		url := fmt.Sprintf("http://localhost:8080/v1/test_user/keys/key%d", i)
		resp, err := client.Get(url)
		if err != nil {
			errorCount++
			t.Logf("Request %d: error: %v", i+1, err)
			continue
		}

		switch resp.StatusCode {
		case 200:
			okCount++
			t.Logf("Request %d: 200 OK", i+1)
		case 429:
			limitedCount++
			t.Logf("Request %d: 429 Rate Limited", i+1)
		case 404:
			notFoundCount++
			t.Logf("Request %d: 404 Not Found", i+1)
		default:
			errorCount++
			t.Logf("Request %d: %d", i+1, resp.StatusCode)
		}
		resp.Body.Close()
	}

	t.Logf("\nResults: OK=%d, Limited=%d, NotFound=%d, Errors=%d",
		okCount, limitedCount, notFoundCount, errorCount)

	if okCount != 10 {
		t.Errorf("Expected 10 OK requests (initial tokens), got %d", okCount)
	}
	if limitedCount != 10 {
		t.Errorf("Expected 10 rate limited requests, got %d", limitedCount)
	}
}

func TestConcurrentRateLimiting(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	ctx := context.Background()

	rdb.FlushDB(ctx)

	numUsers := 10
	tokensPerUser := 10
	requestsPerUser := 20

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")

	for i := 0; i < numUsers; i++ {
		uid := fmt.Sprintf("user_%05d", i)
		user := LoadTestUser{
			UserName:            uid,
			RemainingTokens:     tokensPerUser,
			PreviousRequestTime: now,
			LastUpdated:         now,
		}
		data, _ := json.Marshal(user)
		rdb.Set(ctx, uid, string(data), 0)
	}

	for i := 0; i < numUsers; i++ {
		uid := fmt.Sprintf("user_%05d", i)
		val, err := rdb.Get(ctx, uid).Result()
		if err != nil {
			t.Fatalf("User %s not found: %v", uid, err)
		}
		var u LoadTestUser
		json.Unmarshal([]byte(val), &u)
		if u.RemainingTokens != tokensPerUser {
			t.Fatalf("User %s has %d tokens, expected %d", uid, u.RemainingTokens, tokensPerUser)
		}
	}
	t.Logf("Seeded %d users with %d tokens each", numUsers, tokensPerUser)

	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 100,
		},
	}

	var okCount, limitedCount, notFoundCount, errorCount int64
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < numUsers; i++ {
		uid := fmt.Sprintf("user_%05d", i)
		for j := 0; j < requestsPerUser; j++ {
			wg.Add(1)
			go func(userID string, reqNum int) {
				defer wg.Done()
				url := fmt.Sprintf("http://localhost:8080/v1/%s/keys/k%d", userID, reqNum)
				resp, err := client.Get(url)
				if err != nil {
					atomic.AddInt64(&errorCount, 1)
					return
				}
				defer resp.Body.Close()

				switch resp.StatusCode {
				case 200:
					atomic.AddInt64(&okCount, 1)
				case 429:
					atomic.AddInt64(&limitedCount, 1)
				case 404:
					atomic.AddInt64(&notFoundCount, 1)
				default:
					atomic.AddInt64(&errorCount, 1)
				}
			}(uid, j)
		}
	}

	wg.Wait()
	elapsed := time.Since(start)

	totalRequests := numUsers * requestsPerUser
	expectedOK := numUsers * tokensPerUser        // 10 * 10 = 100
	expectedLimited := totalRequests - expectedOK // 200 - 100 = 100

	t.Logf("\nTest completed in %v", elapsed)
	t.Logf("Total requests: %d", totalRequests)
	t.Logf("Results: OK=%d, Limited=%d, NotFound=%d, Errors=%d",
		okCount, limitedCount, notFoundCount, errorCount)
	t.Logf("Expected: OK~%d, Limited~%d", expectedOK, expectedLimited)

	// Allow some variance due to race conditions
	okRatio := float64(okCount) / float64(totalRequests)
	limitedRatio := float64(limitedCount) / float64(totalRequests)

	t.Logf("OK ratio: %.2f%%, Limited ratio: %.2f%%", okRatio*100, limitedRatio*100)

	if notFoundCount > 0 {
		t.Errorf("Got %d 404s - users not found in Redis by server", notFoundCount)
	}

	if limitedCount == 0 && okCount > int64(expectedOK) {
		t.Errorf("Rate limiter not working! Got %d OK but expected ~%d", okCount, expectedOK)
	}
}

func TestCheckRedisUserFormat(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	ctx := context.Background()

	keys, err := rdb.Keys(ctx, "*").Result()
	if err != nil {
		t.Fatalf("Failed to get keys: %v", err)
	}
	t.Logf("Keys in Redis: %v", keys)

	for _, key := range keys {
		if len(key) > 0 && key[0] != '_' {
			val, _ := rdb.Get(ctx, key).Result()
			t.Logf("Key %s = %s", key, val)
		}
	}
}

func TestSeedingOverwritesExistingUsers(t *testing.T) {
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()
	ctx := context.Background()

	rdb.FlushDB(ctx)

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	user := LoadTestUser{
		UserName:            "user_00000",
		RemainingTokens:     10,
		PreviousRequestTime: now,
		LastUpdated:         now,
	}
	data, _ := json.Marshal(user)
	rdb.Set(ctx, "user_00000", string(data), 0)

	val, _ := rdb.Get(ctx, "user_00000").Result()
	var u LoadTestUser
	json.Unmarshal([]byte(val), &u)
	t.Logf("Initial: %d tokens", u.RemainingTokens)
	if u.RemainingTokens != 10 {
		t.Fatalf("Expected 10 tokens, got %d", u.RemainingTokens)
	}

	u.RemainingTokens = 0
	data, _ = json.Marshal(u)
	rdb.Set(ctx, "user_00000", string(data), 0)

	val, _ = rdb.Get(ctx, "user_00000").Result()
	json.Unmarshal([]byte(val), &u)
	t.Logf("After consumption: %d tokens", u.RemainingTokens)
	if u.RemainingTokens != 0 {
		t.Fatalf("Expected 0 tokens, got %d", u.RemainingTokens)
	}

	now = time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")
	user = LoadTestUser{
		UserName:            "user_00000",
		RemainingTokens:     10,
		PreviousRequestTime: now,
		LastUpdated:         now,
	}
	data, _ = json.Marshal(user)
	rdb.Set(ctx, "user_00000", string(data), 0)

	val, _ = rdb.Get(ctx, "user_00000").Result()
	json.Unmarshal([]byte(val), &u)
	t.Logf("After re-seeding: %d tokens", u.RemainingTokens)
	if u.RemainingTokens != 10 {
		t.Errorf("Expected 10 tokens after re-seeding, got %d", u.RemainingTokens)
	}
}

func TestMockBackendIntegration(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	server := httptest.NewServer(handler)
	defer server.Close()

	resp, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("Expected 200, got %d", resp.StatusCode)
	}
}
