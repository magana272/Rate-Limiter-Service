package ratelimiters

import (
	"fmt"
	"net/http"
	"net/url"
	"ratelimiter/config"
	"ratelimiter/db"
	"ratelimiter/server/handlers"
	"time"
)

type BucketRateLimiter struct {
	DataBase        db.Database
	BucketCapacity  int
	SecondPerTokens int `json:"tokens_in_per_second"`
}

func (rl *BucketRateLimiter) ManageTokens() {
	for {
		time.Sleep(time.Duration(rl.SecondPerTokens) * time.Second)
		rl.DataBase.IncrementAll(rl.BucketCapacity)
	}

}

func (rl *BucketRateLimiter) SetUsersTokenCount(userName string, count int) error {
	err := rl.DataBase.SetUserTokenCount(userName, count)
	if err != nil {
		return err
	}
	return nil
}

func (rl *BucketRateLimiter) SetUserRequestTime(userName string, requestTime time.Time) error {
	err := rl.DataBase.SetUserRequestTime(userName, requestTime)
	if err != nil {
		return err
	}
	return nil
}

func (rl *BucketRateLimiter) UpdateUsersTokenCount(userName string) error {

	err := rl.DataBase.UpdateUsersTokenCount(userName, rl.BucketCapacity)
	if err != nil {
		return err
	}
	return nil

}

func (rl *BucketRateLimiter) GetUsersTokenCount(userName string) int {
	u, err := rl.DataBase.GetUser(userName)
	if err != nil {
		fmt.Println(err)
	}
	return u.GetRemainingTokens()
}

func (rl *BucketRateLimiter) DoesUserExist(userName string) bool {
	return rl.DataBase.DoesUserExist(userName)
}

func (rl *BucketRateLimiter) DecrementUsersTokenCount(userName string) error {
	err := rl.DataBase.DecrementUser(userName)
	if err != nil {
		return err
	}
	return nil
}
func (rl *BucketRateLimiter) IncrementUsersTokenCount(userName string) error {
	err := rl.DataBase.IncrementUser(userName)
	if err != nil {
		return err
	}
	return nil
}

func (rl *BucketRateLimiter) TryConsumeToken(userName string) (bool, int, error) {
	return rl.DataBase.TryConsumeToken(userName)
}

func (rl *BucketRateLimiter) GetUsersPreviousRequestTime(userName string) time.Time {
	user, err := rl.DataBase.GetUser(userName)
	if err != nil {
		return time.Time{}
	}
	return user.GetPreviousRequestTime()
}

func (rl *BucketRateLimiter) RefreshTokensIfNeeded(userName string) {
	return
}

func (rl *BucketRateLimiter) GetSecondsUntilRefresh(userName string) int {
	return rl.SecondPerTokens
}

func (rl *BucketRateLimiter) Initalize() {
	rl.DataBase = db.InitDatabase()
	go rl.ManageTokens()
}

func (rl *BucketRateLimiter) SetDB(setupDB db.Database) error {
	rl.DataBase = setupDB
	return nil
}

func (rl *BucketRateLimiter) Run() error {
	rl.Initalize()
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
