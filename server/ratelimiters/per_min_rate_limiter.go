package ratelimiters

import (
	"fmt"
	"net/http"
	"net/url"
	"ratelimiter/config"
	"ratelimiter/db"
	"ratelimiter/model"
	"ratelimiter/server/handlers"
	"time"
)

type PerMinuteRateLimiter struct {
	RequestsPerMinute int
	Users             map[string]model.UserInterFace
	DataBase          db.Database
}

func (rl *PerMinuteRateLimiter) SetUsersTokenCount(userName string, count int) error {
	err := rl.DataBase.SetUserTokenCount(userName, count)
	if err != nil {
		return err
	}
	return nil
}

func (rl *PerMinuteRateLimiter) SetUserRequestTime(userName string, requestTime time.Time) error {
	err := rl.DataBase.SetUserRequestTime(userName, requestTime)
	if err != nil {
		return err
	}
	return nil
}

func (rl *PerMinuteRateLimiter) UpdateUsersTokenCount(userName string) error {

	rl.DataBase.UpdateUsersTokenCount(userName, rl.RequestsPerMinute)
	return nil

}

func (rl *PerMinuteRateLimiter) GetUsersTokenCount(userName string) int {
	u, err := rl.DataBase.GetUser(userName)
	if err != nil {
		fmt.Println(err)
		return 0
	}
	return u.GetRemainingTokens()
}

func (rl *PerMinuteRateLimiter) DoesUserExist(userName string) bool {
	return rl.DataBase.DoesUserExist(userName)
}

func (rl *PerMinuteRateLimiter) DecrementUsersTokenCount(userName string) error {
	err := rl.DataBase.DecrementUser(userName)
	if err != nil {
		return err
	}
	return nil
}
func (rl *PerMinuteRateLimiter) IncrementUsersTokenCount(userName string) error {
	err := rl.DataBase.IncrementUser(userName)
	if err != nil {
		return err
	}
	return nil
}

// TryConsumeToken atomically checks if tokens > 0 and decrements.
// This prevents race conditions under concurrent load.
func (rl *PerMinuteRateLimiter) TryConsumeToken(userName string) (bool, int, error) {
	return rl.DataBase.TryConsumeToken(userName)
}

func (rl *PerMinuteRateLimiter) GetUsersPreviousRequestTime(userName string) time.Time {
	user, err := rl.DataBase.GetUser(userName)
	if err != nil {
		return time.Time{}
	}
	return user.GetPreviousRequestTime()
}

func (rl *PerMinuteRateLimiter) RefreshTokensIfNeeded(userName string) {
	user, err := rl.DataBase.GetUser(userName)
	if err != nil {
		return
	}
	lastUpdated := user.GetLastUpdated()
	if time.Since(lastUpdated) >= 60*time.Second {
		rl.SetUsersTokenCount(userName, rl.RequestsPerMinute)
		rl.DataBase.SetUserLastUpdated(userName, time.Now())
	}
}

func (rl *PerMinuteRateLimiter) GetSecondsUntilRefresh(userName string) int {
	user, err := rl.DataBase.GetUser(userName)
	if err != nil {
		return 60
	}
	lastUpdated := user.GetLastUpdated()
	elapsed := time.Since(lastUpdated)
	remaining := 60*time.Second - elapsed
	if remaining <= 0 {
		return 0
	}
	return int(remaining.Seconds())
}

func (rl *PerMinuteRateLimiter) Initalize() {
	rl.DataBase = db.InitDatabase()
}

func (rl *PerMinuteRateLimiter) SetDB(setupDB db.Database) error {
	rl.DataBase = setupDB
	return nil
}

func (rl *PerMinuteRateLimiter) Run() error {
	setupDB := db.InitDatabase()
	err := rl.SetDB(setupDB)
	if err != nil {
		return err
	}

	config, err := config.NewConfiguration()
	if err != nil {
		return fmt.Errorf("could not load configuration: %v", err)
	}

	mux := http.NewServeMux()

	for _, resource := range config.Resources {
		urlParsed, _ := url.Parse(resource.Destination_URL)
		proxy := handlers.NewProxy(urlParsed)
		mux.HandleFunc(resource.Endpoint, handlers.ProxyRequestHandler(proxy, urlParsed, resource.Endpoint, rl))
	}

	if err := http.ListenAndServe(config.Server.Host+":"+config.Server.Listen_port, mux); err != nil {
		return fmt.Errorf("could not start the server: %v", err)
	}
	return nil
}
