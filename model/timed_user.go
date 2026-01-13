package model

import (
	"encoding/json"
	"time"
)

type TimedUser struct {
	User
	LastUpdated time.Time
}

func CreateTimedUser(userName string, remainingTokens int, currTime time.Time) TimedUser {
	return TimedUser{
		User:        CreateUser(userName, remainingTokens, currTime),
		LastUpdated: currTime,
	}
}

func (t *TimedUser) UserToString() string {
	data, _ := json.Marshal(t)
	return string(data)
}

func (t *TimedUser) GetLastUpdated() time.Time {
	return t.LastUpdated
}

func (t *TimedUser) SetLastUpdated(updated time.Time) {
	t.LastUpdated = updated
}
