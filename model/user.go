package model

import (
	"encoding/json"
	"time"
)

type UserInterFace interface {
	UserToString() string
	GetUserName() string
	SetRemainingTokens(tokens int)
	GetRemainingTokens() int
	GetPreviousRequestTime() time.Time
	SetPreviousRequestTime(t time.Time)
	GetLastUpdated() time.Time
	SetLastUpdated(t time.Time)
}

type User struct {
	UserName            string
	RemainingTokens     int
	PreviousRequestTime time.Time
	LastUpdated         time.Time
}

func CreateUser(userName string, remainingTokens int, currTime time.Time) User {
	u := User{UserName: userName,
		RemainingTokens:     remainingTokens,
		PreviousRequestTime: currTime,
		LastUpdated:         currTime}
	return u
}

func (u *User) UserToString() string {
	data, _ := json.Marshal(u)
	return string(data)
}

func (u *User) GetUserName() string {
	return u.UserName
}
func (u *User) SetRemainingTokens(tokens int) {
	u.RemainingTokens = tokens
}
func (u *User) GetRemainingTokens() int {
	return u.RemainingTokens
}
func (u *User) GetPreviousRequestTime() time.Time {
	return u.PreviousRequestTime
}
func (u *User) SetPreviousRequestTime(t time.Time) {
	u.PreviousRequestTime = t
}

func (u *User) GetLastUpdated() time.Time {
	return u.PreviousRequestTime
}

func (u *User) SetLastUpdated(t time.Time) {
	u.PreviousRequestTime = t
}
