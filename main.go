package main

import (
	"flag"
	"fmt"
	"log"
	"ratelimiter/server/ratelimiters"
)

func main() {
	limiterType := flag.String("type", "perminute", "Type of rate limiter to use (perminute, bucket)")
	flag.Parse()

	rateLimiter, err := ratelimiters.RateLimiterFactory(ratelimiters.RateLimiterType(*limiterType))
	if err != nil {
		log.Fatalf("could not create rate limiter: %v", err)
	}

	fmt.Printf("Starting server with %s rate limiter\n", *limiterType)
	rateLimiter.Initalize()
	if err := rateLimiter.Run(); err != nil {
		log.Fatalf("could not start the server: %v", err)
	}
}
