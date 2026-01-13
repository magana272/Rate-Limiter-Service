package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"ratelimiter/loadtest"
	"strconv"
	"time"
)

type Scenario struct {
	LimiterType string
	Users       int
	Requests    int
	Tokens      int
	Concurrent  int
	TokenRate   int
}

func loadScenarios(filename string) ([]Scenario, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var scenarios []Scenario
	for i, row := range records {
		if i == 0 { // skip header
			continue
		}
		if len(row) < 5 {
			continue
		}
		users, _ := strconv.Atoi(row[1])
		requests, _ := strconv.Atoi(row[2])
		tokens, _ := strconv.Atoi(row[3])
		concurrent, _ := strconv.Atoi(row[4])
		tokenRate := 60
		if len(row) > 5 {
			tokenRate, _ = strconv.Atoi(row[5])
		}
		scenarios = append(scenarios, Scenario{
			LimiterType: row[0],
			Users:       users,
			Requests:    requests,
			Tokens:      tokens,
			Concurrent:  concurrent,
			TokenRate:   tokenRate,
		})
	}
	return scenarios, nil
}

func main() {
	url := flag.String("url", "http://localhost:8080", "URL to test")
	csvFile := flag.String("csv", "test_scenarios.csv", "CSV file with test scenarios")
	redisHost := flag.String("redis-host", "localhost", "Redis host")
	redisPort := flag.Int("redis-port", 6379, "Redis port")
	limiterFilter := flag.String("type", "", "Filter by limiter type (perminute/bucket)")
	outputCSV := flag.String("output-csv", "", "Export results to CSV file")
	outputJSON := flag.String("output-json", "", "Export results to JSON file")
	plotDir := flag.String("plot", "", "Generate plots to directory")
	flag.Parse()

	scenarios, err := loadScenarios(*csvFile)
	if err != nil {
		fmt.Printf("Error loading scenarios: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Running load tests against %s...\n", *url)
	fmt.Println()

	redisClient := loadtest.NewRedisClient(*redisHost, *redisPort)
	defer redisClient.Close()

	var allStats []loadtest.Stats

	for i, s := range scenarios {
		if *limiterFilter != "" && s.LimiterType != *limiterFilter {
			continue
		}

		fmt.Printf("=== Scenario %d ===\n", i+1)
		fmt.Printf("  Limiter: %s | Users: %d | Requests/User: %d | Tokens: %d | Concurrent: %d\n",
			s.LimiterType, s.Users, s.Requests, s.Tokens, s.Concurrent)

		cfg := loadtest.Config{
			URL:         *url,
			Users:       s.Users,
			Requests:    s.Requests,
			Concurrent:  s.Concurrent,
			RedisHost:   *redisHost,
			RedisPort:   *redisPort,
			Tokens:      s.Tokens,
			LimiterType: s.LimiterType,
			TokenRate:   s.TokenRate,
			RedisClient: redisClient,
		}

		stats := loadtest.Run(cfg)
		allStats = append(allStats, stats)
		loadtest.PrintStats(stats, s.Tokens)

		time.Sleep(200 * time.Millisecond)
	}

	if *outputCSV != "" {
		if err := loadtest.ExportCSV(allStats, *outputCSV); err != nil {
			fmt.Printf("Error exporting CSV: %v\n", err)
		} else {
			fmt.Printf("\nResults exported to %s\n", *outputCSV)
		}
	}

	if *outputJSON != "" {
		if err := loadtest.ExportJSON(allStats, *outputJSON); err != nil {
			fmt.Printf("Error exporting JSON: %v\n", err)
		} else {
			fmt.Printf("Results exported to %s\n", *outputJSON)
		}
	}

	// Generate plots
	if *plotDir != "" {
		fmt.Printf("\nGenerating plots to %s...\n", *plotDir)
		if err := loadtest.GenerateAllPlots(allStats, *plotDir); err != nil {
			fmt.Printf("Error generating plots: %v\n", err)
		} else {
			fmt.Println("Plots generated:")
			fmt.Println("  - throughput_vs_users.png")
			fmt.Println("  - latency_vs_users.png")
			fmt.Println("  - success_ratio_vs_users.png")
			fmt.Println("  - rate_limited_comparison.png")
		}
	}
}
