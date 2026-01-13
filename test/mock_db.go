package test

import (
	"ratelimiter/model"
	"time"
)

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
	_, exists := m.users[username]
	return exists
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

func (m *MockDB) TryConsumeToken(username string) (bool, int, error) {
	if user, ok := m.users[username]; ok {
		tokens := user.GetRemainingTokens()
		if tokens <= 0 {
			return false, tokens, nil
		}
		user.SetRemainingTokens(tokens - 1)
		return true, tokens - 1, nil
	}
	return false, 0, nil
}

func NewMockDatabase() *MockDB {
	return &MockDB{
		users: make(map[string]model.UserInterFace),
	}
}
