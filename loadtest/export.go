package loadtest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
)

func ExportCSV(stats []Stats, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return WriteCSV(stats, f)
}

func WriteCSV(stats []Stats, w io.Writer) error {
	writer := csv.NewWriter(w)
	defer writer.Flush()

	header := []string{
		"limiter_type", "users", "requests_per_user", "total_requests",
		"successful", "rate_limited", "not_found", "errors",
		"total_time_sec", "throughput_rps", "avg_ms", "min_ms", "max_ms",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	for _, s := range stats {
		row := []string{
			s.LimiterType,
			strconv.Itoa(s.Users),
			strconv.Itoa(s.RequestsPerUser),
			strconv.Itoa(s.TotalRequests),
			strconv.FormatInt(s.Successful, 10),
			strconv.FormatInt(s.RateLimited, 10),
			strconv.FormatInt(s.NotFound, 10),
			strconv.FormatInt(s.Errors, 10),
			fmt.Sprintf("%.3f", s.TotalTime),
			fmt.Sprintf("%.2f", s.Throughput),
			fmt.Sprintf("%.2f", s.AvgResponseMs),
			fmt.Sprintf("%.2f", s.MinResponseMs),
			fmt.Sprintf("%.2f", s.MaxResponseMs),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}
	return writer.Error()
}

func ExportJSON(stats []Stats, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	encoder := json.NewEncoder(f)
	encoder.SetIndent("", "  ")
	return encoder.Encode(stats)
}
