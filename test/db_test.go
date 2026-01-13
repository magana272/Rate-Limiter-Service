package test

import (
	"ratelimiter/db"
	"ratelimiter/model"
	"testing"
	"time"
)

// Tests

func TestMockDBSaveAndGetUser(t *testing.T) {
	db := NewMockDB()
	user := model.CreateUser("test_user", 10, time.Now())

	err := db.SaveUser(&user)
	if err != nil {
		t.Fatalf("SaveUser failed: %v", err)
	}

	retrieved, err := db.GetUser("test_user")
	if err != nil {
		t.Fatalf("GetUser failed: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Expected user, got nil")
	}

	if retrieved.GetUserName() != "test_user" {
		t.Errorf("Expected username 'test_user', got '%s'", retrieved.GetUserName())
	}

	if retrieved.GetRemainingTokens() != 10 {
		t.Errorf("Expected 10 tokens, got %d", retrieved.GetRemainingTokens())
	}
}

func TestMockDBDoesUserExist(t *testing.T) {
	db := NewMockDB()

	if db.DoesUserExist("nonexistent") {
		t.Error("Expected false for nonexistent user")
	}

	user := model.CreateUser("existing_user", 5, time.Now())
	db.SaveUser(&user)

	if !db.DoesUserExist("existing_user") {
		t.Error("Expected true for existing user")
	}
}

func TestMockDBDecrementUser(t *testing.T) {
	db := NewMockDB()
	user := model.CreateUser("test_user", 10, time.Now())
	db.SaveUser(&user)

	err := db.DecrementUser("test_user")
	if err != nil {
		t.Fatalf("DecrementUser failed: %v", err)
	}

	retrieved, _ := db.GetUser("test_user")
	if retrieved.GetRemainingTokens() != 9 {
		t.Errorf("Expected 9 tokens after decrement, got %d", retrieved.GetRemainingTokens())
	}
}

func TestMockDBIncrementUser(t *testing.T) {
	db := NewMockDB()
	user := model.CreateUser("test_user", 10, time.Now())
	db.SaveUser(&user)

	err := db.IncrementUser("test_user")
	if err != nil {
		t.Fatalf("IncrementUser failed: %v", err)
	}

	retrieved, _ := db.GetUser("test_user")
	if retrieved.GetRemainingTokens() != 11 {
		t.Errorf("Expected 11 tokens after increment, got %d", retrieved.GetRemainingTokens())
	}
}

func TestMockDBSetUserTokenCount(t *testing.T) {
	db := NewMockDB()
	user := model.CreateUser("test_user", 10, time.Now())
	db.SaveUser(&user)

	err := db.SetUserTokenCount("test_user", 50)
	if err != nil {
		t.Fatalf("SetUserTokenCount failed: %v", err)
	}

	retrieved, _ := db.GetUser("test_user")
	if retrieved.GetRemainingTokens() != 50 {
		t.Errorf("Expected 50 tokens, got %d", retrieved.GetRemainingTokens())
	}
}

func TestMockDBSetUserRequestTime(t *testing.T) {
	db := NewMockDB()
	initialTime := time.Now()
	user := model.CreateUser("test_user", 10, initialTime)
	db.SaveUser(&user)

	newTime := initialTime.Add(30 * time.Second)
	err := db.SetUserRequestTime("test_user", newTime)
	if err != nil {
		t.Fatalf("SetUserRequestTime failed: %v", err)
	}

	retrieved, _ := db.GetUser("test_user")
	if !retrieved.GetPreviousRequestTime().Equal(newTime) {
		t.Errorf("Expected request time %v, got %v", newTime, retrieved.GetPreviousRequestTime())
	}
}

func TestMockDBSetUserLastUpdated(t *testing.T) {
	db := NewMockDB()
	initialTime := time.Now()
	user := model.CreateUser("test_user", 10, initialTime)
	db.SaveUser(&user)

	newTime := initialTime.Add(60 * time.Second)
	err := db.SetUserLastUpdated("test_user", newTime)
	if err != nil {
		t.Fatalf("SetUserLastUpdated failed: %v", err)
	}

	retrieved, _ := db.GetUser("test_user")
	if !retrieved.GetLastUpdated().Equal(newTime) {
		t.Errorf("Expected last updated %v, got %v", newTime, retrieved.GetLastUpdated())
	}
}

func TestDatabaseInterfaceCompliance(t *testing.T) {
	var _ db.Database = (*MockDB)(nil)
}
