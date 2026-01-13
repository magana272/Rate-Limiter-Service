package interfaces

import (
	"ratelimiter/db"
	"time"
)

type (
	RLServer interface {
		Run() error
		validate(userName string) error
	}
)

type RateLimiter interface {
	Initalize()
	Run() error
	DoesUserExist(userName string) bool
	DecrementUsersTokenCount(userName string) error
	IncrementUsersTokenCount(userName string) error
	SetUsersTokenCount(userName string, count int) error
	SetUserRequestTime(userName string, requestTime time.Time) error
	GetUsersPreviousRequestTime(userName string) time.Time
	GetUsersTokenCount(userName string) int
	UpdateUsersTokenCount(userName string) error
	RefreshTokensIfNeeded(userName string)
	GetSecondsUntilRefresh(userName string) int
	SetDB(db db.Database) error
	TryConsumeToken(userName string) (bool, int, error)
}
