package db

import (
	"context"
	"encoding/json"
	"os"
	"ratelimiter/model"
	"time"

	"github.com/redis/go-redis/v9"
)

type Database interface {
	SaveUser(user model.UserInterFace) error
	GetUser(userName string) (model.UserInterFace, error)
	DecrementUser(username string) error
	IncrementUser(username string) error
	DoesUserExist(username string) bool
	SetUserTokenCount(userName string, count int) error
	SetUserRequestTime(userName string, requestTime time.Time) error
	UpdateUsersTokenCount(userName string, maxTokens int) error
	SetUserLastUpdated(userName string, lastUpdated time.Time) error
	IncrementAll(capacity int)
	TryConsumeToken(username string) (bool, int, error)
}

type RedisDB struct {
	Client *redis.Client
}

func (db *RedisDB) IncrementAll(capacity int) {
	ctx := context.Background()
	var cursor uint64
	for {
		keys, nextCursor, err := db.Client.Scan(ctx, cursor, "*", 100).Result()
		if err != nil {
			return
		}
		for _, key := range keys {
			val, err := db.Client.Get(ctx, key).Result()
			if err != nil {
				continue
			}
			var user model.User
			err = json.Unmarshal([]byte(val), &user)
			if err != nil {
				continue
			}
			user.SetRemainingTokens(user.GetRemainingTokens() + 1)
			if user.GetRemainingTokens() > capacity {
				user.SetRemainingTokens(capacity)
			}
			db.Client.Set(ctx, key, user.UserToString(), 0)
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
}
func (db RedisDB) DoesUserExist(username string) bool {
	count, err := db.Client.Exists(context.Background(), username).Result()
	if err != nil {
		return false
	}
	if count > 0 {
		return true
	}
	return false
}

func (db *RedisDB) DecrementUser(username string) error {
	ctx := context.Background()

	txf := func(tx *redis.Tx) error {
		val, err := tx.Get(ctx, username).Result()
		if err != nil {
			return err
		}

		var user model.User
		err = json.Unmarshal([]byte(val), &user)
		if err != nil {
			return err
		}

		user.SetRemainingTokens(user.GetRemainingTokens() - 1)

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, username, user.UserToString(), 0)
			return nil
		})
		return err
	}

	const maxRetries = 100
	for i := 0; i < maxRetries; i++ {
		err := db.Client.Watch(ctx, txf, username)
		if err == nil {
			return nil
		}
		if err == redis.TxFailedErr {
			continue
		}
		return err
	}
	return redis.TxFailedErr
}

func (db *RedisDB) IncrementUser(username string) error {
	ctx := context.Background()

	txf := func(tx *redis.Tx) error {
		val, err := tx.Get(ctx, username).Result()
		if err != nil {
			return err
		}

		var user model.User
		err = json.Unmarshal([]byte(val), &user)
		if err != nil {
			return err
		}

		user.SetRemainingTokens(user.GetRemainingTokens() + 1)

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, username, user.UserToString(), 0)
			return nil
		})
		return err
	}

	const maxRetries = 100
	for i := 0; i < maxRetries; i++ {
		err := db.Client.Watch(ctx, txf, username)
		if err == nil {
			return nil
		}
		if err == redis.TxFailedErr {
			continue
		}
		return err
	}
	return redis.TxFailedErr
}

func (db *RedisDB) TryConsumeToken(username string) (bool, int, error) {
	ctx := context.Background()

	var allowed bool
	var remainingTokens int

	txf := func(tx *redis.Tx) error {
		val, err := tx.Get(ctx, username).Result()
		if err != nil {
			return err
		}

		var user model.User
		err = json.Unmarshal([]byte(val), &user)
		if err != nil {
			return err
		}

		currentTokens := user.GetRemainingTokens()
		if currentTokens <= 0 {
			allowed = false
			remainingTokens = currentTokens
			return nil
		}
		allowed = true
		remainingTokens = currentTokens - 1
		user.SetRemainingTokens(remainingTokens)

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.Set(ctx, username, user.UserToString(), 0)
			return nil
		})
		return err
	}

	const maxRetries = 100
	for i := 0; i < maxRetries; i++ {
		err := db.Client.Watch(ctx, txf, username)
		if err == nil {
			return allowed, remainingTokens, nil
		}
		if err == redis.TxFailedErr {
			continue
		}
		return false, 0, err
	}
	return false, 0, redis.TxFailedErr
}

func (rdb RedisDB) GetUser(userName string) (model.UserInterFace, error) {
	ctx := context.Background()
	val, err := rdb.Client.Get(ctx, userName).Result()
	if err != nil {
		return nil, err
	}
	user := model.User{}
	err = json.Unmarshal([]byte(val), &user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (rdb RedisDB) SaveUser(user model.UserInterFace) error {
	ctx := context.Background()
	return rdb.Client.Set(ctx, user.GetUserName(), user.UserToString(), 0).Err()
}
func (rdb RedisDB) SetUserTokenCount(userName string, count int) error {
	ctx := context.Background()
	user, err := rdb.GetUser(userName)
	if err != nil {
		return err
	}
	user.SetRemainingTokens(count)
	return rdb.Client.Set(ctx, userName, user.UserToString(), 0).Err()
}
func (rdb RedisDB) SetUserRequestTime(userName string, requestTime time.Time) error {
	ctx := context.Background()
	user, err := rdb.GetUser(userName)
	if err != nil {
		return err
	}
	user.SetPreviousRequestTime(requestTime)
	return rdb.Client.Set(ctx, userName, user.UserToString(), 0).Err()
}
func (rdb RedisDB) UpdateUsersTokenCount(userName string, maxTokens int) error {
	ctx := context.Background()
	user, err := rdb.GetUser(userName)
	if err != nil {
		return err
	}
	user.SetRemainingTokens(maxTokens)
	return rdb.Client.Set(ctx, userName, user.UserToString(), 0).Err()
}

func (rdb RedisDB) SetUserLastUpdated(userName string, lastUpdated time.Time) error {
	ctx := context.Background()
	user, err := rdb.GetUser(userName)
	if err != nil {
		return err
	}
	user.SetLastUpdated(lastUpdated)
	return rdb.Client.Set(ctx, userName, user.UserToString(), 0).Err()
}

func getRedisAddr() string {
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("REDIS_PORT")
	if port == "" {
		port = "6379"
	}
	return host + ":" + port
}

func InitDatabase() Database {
	client := redis.NewClient(&redis.Options{
		Addr:            getRedisAddr(),
		Password:        "",              // No password set
		DB:              0,               // Use default DB
		Protocol:        3,               // Connection protocol
		PoolSize:        100,             // Base pool size for high concurrency
		MinIdleConns:    3,               // Keep connections warm
		MaxIdleConns:    100,             // Limit idle connections
		MaxActiveConns:  100,             // Hard limit to prevent port exhaustion
		PoolFIFO:        true,            // Close idle connections faster
		ConnMaxIdleTime: 5 * time.Minute, // Close idle connections after 5 min
		PoolTimeout:     30 * time.Second,
		DialTimeout:     15 * time.Second,
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    15 * time.Second,
		MaxRetries:      5,
	})
	ctx := context.Background()
	u := model.CreateUser("magana_magana", 10, time.Now())
	uString := u.UserToString()
	err := client.Set(ctx, "manuel_magana", uString, 0).Err()
	if err != nil {
		panic(err)
	}

	return &RedisDB{Client: client}
}
