package ratelimiters

import (
	"fmt"
	"ratelimiter/db"
	"ratelimiter/model"
	"ratelimiter/server/interfaces"
)

type RateLimiterType string

const (
	PerMinuteType RateLimiterType = "perminute"
	BucketType    RateLimiterType = "bucket"
)

type RateLimiterConfig struct {
	RequestsPerMinute int
	BucketCapacity    int
	SecondPerTokens   int
	Database          db.Database
}

func DefaultConfig() RateLimiterConfig {
	return RateLimiterConfig{
		RequestsPerMinute: 10,
		BucketCapacity:    10,
		SecondPerTokens:   1,
	}
}

func RateLimiterFactory(rlType RateLimiterType) (interfaces.RateLimiter, error) {
	return RateLimiterFactoryWithConfig(rlType, DefaultConfig())
}

func RateLimiterFactoryWithConfig(rlType RateLimiterType, config RateLimiterConfig) (interfaces.RateLimiter, error) {
	switch rlType {
	case PerMinuteType:
		return &PerMinuteRateLimiter{
			RequestsPerMinute: config.RequestsPerMinute,
			Users:             make(map[string]model.UserInterFace),
			DataBase:          config.Database,
		}, nil
	case BucketType:
		return &BucketRateLimiter{
			BucketCapacity:  config.BucketCapacity,
			SecondPerTokens: config.SecondPerTokens,
			DataBase:        config.Database,
		}, nil
	default:
		return nil, fmt.Errorf("unknown rate limiter type: %s", rlType)
	}
}

func GetAvailableTypes() []RateLimiterType {
	return []RateLimiterType{PerMinuteType, BucketType}
}
