package test

import (
	"encoding/json"
	"ratelimiter/model"
	"testing"
	"time"
)

func TestCreateUser(t *testing.T) {
	now := time.Now()
	user := model.CreateUser("test_user", 10, now)

	if user.GetUserName() != "test_user" {
		t.Errorf("Expected username 'test_user', got '%s'", user.GetUserName())
	}

	if user.GetRemainingTokens() != 10 {
		t.Errorf("Expected 10 remaining tokens, got %d", user.GetRemainingTokens())
	}

	if !user.GetPreviousRequestTime().Equal(now) {
		t.Errorf("Expected previous request time %v, got %v", now, user.GetPreviousRequestTime())
	}
}

func TestUserSetRemainingTokens(t *testing.T) {
	user := model.CreateUser("test_user", 10, time.Now())

	user.SetRemainingTokens(5)
	if user.GetRemainingTokens() != 5 {
		t.Errorf("Expected 5 remaining tokens, got %d", user.GetRemainingTokens())
	}

	user.SetRemainingTokens(0)
	if user.GetRemainingTokens() != 0 {
		t.Errorf("Expected 0 remaining tokens, got %d", user.GetRemainingTokens())
	}
}

func TestUserSetPreviousRequestTime(t *testing.T) {
	originalTime := time.Now()
	user := model.CreateUser("test_user", 10, originalTime)

	newTime := originalTime.Add(time.Minute)
	user.SetPreviousRequestTime(newTime)

	if !user.GetPreviousRequestTime().Equal(newTime) {
		t.Errorf("Expected previous request time %v, got %v", newTime, user.GetPreviousRequestTime())
	}
}

func TestUserToString(t *testing.T) {
	now := time.Now()
	user := model.CreateUser("test_user", 10, now)

	jsonStr := user.UserToString()

	var parsed map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &parsed)
	if err != nil {
		t.Errorf("ToString() did not produce valid JSON: %v", err)
	}

	if parsed["UserName"] != "test_user" {
		t.Errorf("Expected UserName 'test_user' in JSON, got %v", parsed["UserName"])
	}

	if int(parsed["RemainingTokens"].(float64)) != 10 {
		t.Errorf("Expected RemainingTokens 10 in JSON, got %v", parsed["RemainingTokens"])
	}
}

func TestUserTokenOperations(t *testing.T) {
	user := model.CreateUser("test_user", 100, time.Now())

	// Test decrementing tokens
	for i := 100; i >= 0; i -= 10 {
		user.SetRemainingTokens(i)
		if user.GetRemainingTokens() != i {
			t.Errorf("Expected %d tokens, got %d", i, user.GetRemainingTokens())
		}
	}
}

func TestUserTimeTracking(t *testing.T) {
	initialTime := time.Now()
	user := model.CreateUser("test_user", 10, initialTime)

	// Simulate requests over time
	times := []time.Duration{
		time.Second,
		time.Minute,
		time.Hour,
	}

	for _, d := range times {
		newTime := initialTime.Add(d)
		user.SetPreviousRequestTime(newTime)
		if !user.GetPreviousRequestTime().Equal(newTime) {
			t.Errorf("Expected time %v, got %v", newTime, user.GetPreviousRequestTime())
		}
	}
}

func TestUserJSONRoundTrip(t *testing.T) {
	now := time.Now().Truncate(time.Second) // Truncate for JSON precision
	original := model.CreateUser("test_user", 50, now)

	// Convert to JSON
	jsonStr := original.UserToString()

	// Parse back
	var parsed model.User
	err := json.Unmarshal([]byte(jsonStr), &parsed)
	if err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if parsed.UserName != original.UserName {
		t.Errorf("UserName mismatch: expected %s, got %s", original.UserName, parsed.UserName)
	}

	if parsed.RemainingTokens != original.RemainingTokens {
		t.Errorf("RemainingTokens mismatch: expected %d, got %d", original.RemainingTokens, parsed.RemainingTokens)
	}
}

func TestUserZeroTokens(t *testing.T) {
	user := model.CreateUser("limited_user", 0, time.Now())

	if user.GetRemainingTokens() != 0 {
		t.Errorf("Expected 0 tokens, got %d", user.GetRemainingTokens())
	}
}

func TestUserNegativeTokens(t *testing.T) {
	user := model.CreateUser("test_user", 10, time.Now())
	user.SetRemainingTokens(-5) // Testing edge case

	if user.GetRemainingTokens() != -5 {
		t.Errorf("Expected -5 tokens (edge case), got %d", user.GetRemainingTokens())
	}
}

func BenchmarkUserGetOperations(b *testing.B) {
	user := model.CreateUser("benchmark_user", 100, time.Now())

	b.Run("GetUserName", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			user.GetUserName()
		}
	})

	b.Run("GetRemainingTokens", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			user.GetRemainingTokens()
		}
	})

	b.Run("GetPreviousRequestTime", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			user.GetPreviousRequestTime()
		}
	})
}

func BenchmarkUserSetOperations(b *testing.B) {
	user := model.CreateUser("benchmark_user", 100, time.Now())
	now := time.Now()

	b.Run("SetRemainingTokens", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			user.SetRemainingTokens(i % 100)
		}
	})

	b.Run("SetPreviousRequestTime", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			user.SetPreviousRequestTime(now)
		}
	})
}
