package loadtest

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

type Stats struct {
	LimiterType     string  `json:"limiter_type"`
	Users           int     `json:"users"`
	RequestsPerUser int     `json:"requests_per_user"`
	TotalRequests   int     `json:"total_requests"`
	Successful      int64   `json:"successful"`
	RateLimited     int64   `json:"rate_limited"`
	NotFound        int64   `json:"not_found"`
	Errors          int64   `json:"errors"`
	TotalTime       float64 `json:"total_time"`
	AvgResponseMs   float64 `json:"avg_response_ms"`
	MinResponseMs   float64 `json:"min_response_ms"`
	MaxResponseMs   float64 `json:"max_response_ms"`
	Throughput      float64 `json:"throughput"`
}

type Config struct {
	URL         string
	Users       int
	Requests    int
	Concurrent  int
	RedisHost   string
	RedisPort   int
	Tokens      int
	LimiterType string
	TokenRate   int
	RedisClient *redis.Client
}

func DefaultConfig() Config {
	return Config{
		URL:         "http://localhost:8080",
		Users:       100,
		Requests:    20,
		Concurrent:  500,
		RedisHost:   "localhost",
		RedisPort:   6379,
		Tokens:      5,
		LimiterType: "perminute",
		TokenRate:   60,
	}
}

func NewRedisClient(host string, port int) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:            fmt.Sprintf("%s:%d", host, port),
		PoolSize:        10, // Small pool - reused across scenarios
		MinIdleConns:    2,
		MaxIdleConns:    5,
		MaxActiveConns:  10,
		PoolFIFO:        true,
		ConnMaxIdleTime: 5 * time.Minute,
		PoolTimeout:     30 * time.Second,
		DialTimeout:     5 * time.Second,
		MaxRetries:      5,
	})
}

type User struct {
	UserName            string `json:"UserName"`
	RemainingTokens     int    `json:"RemainingTokens"`
	PreviousRequestTime string `json:"PreviousRequestTime"`
	LastUpdated         string `json:"LastUpdated"`
}

func SeedUsers(rdb *redis.Client, numUsers int, tokens int) error {
	ctx := context.Background()

	if err := rdb.FlushDB(ctx).Err(); err != nil {
		return fmt.Errorf("failed to flush Redis: %v", err)
	}

	now := time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z")

	batchSize := 100
	seeded := 0
	for start := 0; start < numUsers; start += batchSize {
		end := start + batchSize
		if end > numUsers {
			end = numUsers
		}

		pipe := rdb.Pipeline()
		for i := start; i < end; i++ {
			uid := fmt.Sprintf("user_%05d", i)
			user := User{
				UserName:            uid,
				RemainingTokens:     tokens,
				PreviousRequestTime: now,
				LastUpdated:         now,
			}
			data, _ := json.Marshal(user)
			pipe.Set(ctx, uid, string(data), 0)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return err
		}
		seeded = end
	}

	return nil
}

func sendRequest(client *http.Client, url string) (int, float64) {
	start := time.Now()
	resp, err := client.Get(url)
	elapsed := time.Since(start).Seconds() * 1000
	if err != nil {
		return 0, elapsed
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode, elapsed
}

func Run(cfg Config) Stats {
	rdb := cfg.RedisClient
	ownClient := false
	if rdb == nil {
		rdb = NewRedisClient(cfg.RedisHost, cfg.RedisPort)
		ownClient = true
		defer rdb.Close()
	}

	if err := SeedUsers(rdb, cfg.Users, cfg.Tokens); err != nil {
		log.Printf("ERROR: failed to seed users: %v", err)
		return Stats{
			LimiterType:     cfg.LimiterType,
			Users:           cfg.Users,
			RequestsPerUser: cfg.Requests,
			TotalRequests:   cfg.Users * cfg.Requests,
			Errors:          int64(cfg.Users * cfg.Requests),
		}
	}

	time.Sleep(100 * time.Millisecond)

	_ = ownClient

	client := &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:          200,
			MaxIdleConnsPerHost:   200,
			MaxConnsPerHost:       200,
			IdleConnTimeout:       120 * time.Second,
			ResponseHeaderTimeout: 30 * time.Second,
			DisableKeepAlives:     false,
		},
	}

	var (
		successful  int64
		rateLimited int64
		notFound    int64
		errors      int64
		totalMs     float64
		minMs       float64 = math.MaxFloat64
		maxMs       float64
		mu          sync.Mutex
	)

	sem := make(chan struct{}, cfg.Concurrent)
	var wg sync.WaitGroup

	start := time.Now()

	for i := 0; i < cfg.Users; i++ {
		userID := fmt.Sprintf("user_%05d", i)
		for j := 0; j < cfg.Requests; j++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(uid string, reqNum int) {
				defer wg.Done()
				defer func() { <-sem }()

				reqURL := fmt.Sprintf("%s/v1/%s/keys/k%d", cfg.URL, uid, reqNum)
				status, ms := sendRequest(client, reqURL)

				mu.Lock()
				totalMs += ms
				if ms < minMs {
					minMs = ms
				}
				if ms > maxMs {
					maxMs = ms
				}
				mu.Unlock()

				switch status {
				case 200:
					atomic.AddInt64(&successful, 1)
				case 429:
					atomic.AddInt64(&rateLimited, 1)
				case 404:
					atomic.AddInt64(&notFound, 1)
				default:
					atomic.AddInt64(&errors, 1)
				}
			}(userID, j)
		}
	}

	wg.Wait()
	elapsed := time.Since(start).Seconds()

	totalRequests := cfg.Users * cfg.Requests
	avgMs := 0.0
	if totalRequests > 0 {
		avgMs = totalMs / float64(totalRequests)
	}
	if minMs == math.MaxFloat64 {
		minMs = 0
	}

	return Stats{
		LimiterType:     cfg.LimiterType,
		Users:           cfg.Users,
		RequestsPerUser: cfg.Requests,
		TotalRequests:   totalRequests,
		Successful:      successful,
		RateLimited:     rateLimited,
		NotFound:        notFound,
		Errors:          errors,
		TotalTime:       elapsed,
		AvgResponseMs:   avgMs,
		MinResponseMs:   minMs,
		MaxResponseMs:   maxMs,
		Throughput:      float64(totalRequests) / elapsed,
	}
}

func PrintStats(stats Stats, tokens int) {
	expectedSuccess := stats.Users * min(stats.RequestsPerUser, tokens)
	expectedLimited := stats.TotalRequests - expectedSuccess

	successOK := abs(int(stats.Successful)-expectedSuccess) <= stats.Users
	limitedOK := abs(int(stats.RateLimited)-expectedLimited) <= stats.Users

	status := "WARN"
	if successOK && limitedOK && stats.RateLimited > 0 {
		status = "OK"
	}

	fmt.Printf("[%-10s] %5d users x %d req | ok:%6d limited:%6d | %7.0f req/s | %5.1fms avg | %s\n",
		stats.LimiterType, stats.Users, stats.RequestsPerUser,
		stats.Successful, stats.RateLimited,
		stats.Throughput, stats.AvgResponseMs, status)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
