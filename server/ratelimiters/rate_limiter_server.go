package ratelimiters

import (
	"ratelimiter/db"
	"ratelimiter/model"
)

func NewRateLimiter(requestsPerMinute int, database db.Database) PerMinuteRateLimiter {
	return PerMinuteRateLimiter{
		RequestsPerMinute: requestsPerMinute,
		Users:             make(map[string]model.UserInterFace),
		DataBase:          database,
	}
}
