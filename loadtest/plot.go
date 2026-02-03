package loadtest

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

var (
	colorPerminute = color.RGBA{R: 66, G: 133, B: 244, A: 255} // Blue
	colorBucket    = color.RGBA{R: 234, G: 67, B: 53, A: 255}  // Red
)

// GenerateAllPlots creates all plots in the given directory
func GenerateAllPlots(stats []Stats, dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	if err := PlotThroughputVsUsers(stats, filepath.Join(dir, "throughput_vs_users.png")); err != nil {
		return fmt.Errorf("throughput plot: %w", err)
	}
	if err := PlotLatencyVsUsers(stats, filepath.Join(dir, "latency_vs_users.png")); err != nil {
		return fmt.Errorf("latency plot: %w", err)
	}
	if err := PlotSuccessRatioVsUsers(stats, filepath.Join(dir, "success_ratio_vs_users.png")); err != nil {
		return fmt.Errorf("success ratio plot: %w", err)
	}
	if err := PlotRateLimitedComparison(stats, filepath.Join(dir, "rate_limited_comparison.png")); err != nil {
		return fmt.Errorf("rate limited comparison plot: %w", err)
	}

	return nil
}

// PlotThroughputVsUsers creates a line chart of throughput (req/s) vs number of users
func PlotThroughputVsUsers(stats []Stats, filename string) error {
	p := plot.New()
	p.Title.Text = "Throughput vs Users"
	p.X.Label.Text = "Users"
	p.Y.Label.Text = "Throughput (req/s)"

	perminuteData, bucketData := splitByLimiter(stats)

	if len(perminuteData) > 0 {
		pts := makeXYPoints(perminuteData, func(s Stats) (float64, float64) {
			return float64(s.Users), s.Throughput
		})
		line, points, _ := plotter.NewLinePoints(pts)
		line.Color = colorPerminute
		points.Color = colorPerminute
		p.Add(line, points)
		p.Legend.Add("perminute", line, points)
	}

	if len(bucketData) > 0 {
		pts := makeXYPoints(bucketData, func(s Stats) (float64, float64) {
			return float64(s.Users), s.Throughput
		})
		line, points, _ := plotter.NewLinePoints(pts)
		line.Color = colorBucket
		points.Color = colorBucket
		p.Add(line, points)
		p.Legend.Add("bucket", line, points)
	}

	p.Legend.Top = true
	p.Y.Min = 0
	return p.Save(8*vg.Inch, 5*vg.Inch, filename)
}

// PlotLatencyVsUsers creates a line chart showing avg/min/max latency vs users
func PlotLatencyVsUsers(stats []Stats, filename string) error {
	p := plot.New()
	p.Title.Text = "Response Latency vs Users"
	p.X.Label.Text = "Users"
	p.Y.Label.Text = "Latency (ms)"

	perminuteData, bucketData := splitByLimiter(stats)

	// Perminute avg latency
	if len(perminuteData) > 0 {
		ptsAvg := makeXYPoints(perminuteData, func(s Stats) (float64, float64) {
			return float64(s.Users), s.AvgResponseMs
		})
		lineAvg, pointsAvg, _ := plotter.NewLinePoints(ptsAvg)
		lineAvg.Color = colorPerminute
		pointsAvg.Color = colorPerminute
		p.Add(lineAvg, pointsAvg)
		p.Legend.Add("perminute avg", lineAvg)

		ptsMax := makeXYPoints(perminuteData, func(s Stats) (float64, float64) {
			return float64(s.Users), s.MaxResponseMs
		})
		lineMax, _, _ := plotter.NewLinePoints(ptsMax)
		lineMax.Color = colorPerminute
		lineMax.Dashes = []vg.Length{vg.Points(5), vg.Points(5)}
		p.Add(lineMax)
		p.Legend.Add("perminute max", lineMax)
	}

	// Bucket avg latency
	if len(bucketData) > 0 {
		ptsAvg := makeXYPoints(bucketData, func(s Stats) (float64, float64) {
			return float64(s.Users), s.AvgResponseMs
		})
		lineAvg, pointsAvg, _ := plotter.NewLinePoints(ptsAvg)
		lineAvg.Color = colorBucket
		pointsAvg.Color = colorBucket
		p.Add(lineAvg, pointsAvg)
		p.Legend.Add("bucket avg", lineAvg)

		ptsMax := makeXYPoints(bucketData, func(s Stats) (float64, float64) {
			return float64(s.Users), s.MaxResponseMs
		})
		lineMax, _, _ := plotter.NewLinePoints(ptsMax)
		lineMax.Color = colorBucket
		lineMax.Dashes = []vg.Length{vg.Points(5), vg.Points(5)}
		p.Add(lineMax)
		p.Legend.Add("bucket max", lineMax)
	}

	p.Legend.Top = true
	p.Y.Min = 0
	return p.Save(8*vg.Inch, 5*vg.Inch, filename)
}

// PlotSuccessRatioVsUsers shows the ratio of successful requests vs users
func PlotSuccessRatioVsUsers(stats []Stats, filename string) error {
	p := plot.New()
	p.Title.Text = "Success Rate vs Users"
	p.X.Label.Text = "Users"
	p.Y.Label.Text = "Success Rate (%)"

	// Force Y axis to 0-100 by adding invisible anchor points
	anchor := plotter.XYs{{X: 0, Y: 0}, {X: 0, Y: 100}}
	anchorScatter, _ := plotter.NewScatter(anchor)
	anchorScatter.Color = color.RGBA{A: 0} // fully transparent
	p.Add(anchorScatter)

	perminuteData, bucketData := splitByLimiter(stats)

	if len(perminuteData) > 0 {
		pts := makeXYPoints(perminuteData, func(s Stats) (float64, float64) {
			if s.TotalRequests == 0 {
				return float64(s.Users), 0
			}
			return float64(s.Users), float64(s.Successful) / float64(s.TotalRequests) * 100
		})
		line, points, _ := plotter.NewLinePoints(pts)
		line.Color = colorPerminute
		points.Color = colorPerminute
		p.Add(line, points)
		p.Legend.Add("perminute", line, points)
	}

	if len(bucketData) > 0 {
		pts := makeXYPoints(bucketData, func(s Stats) (float64, float64) {
			if s.TotalRequests == 0 {
				return float64(s.Users), 0
			}
			return float64(s.Users), float64(s.Successful) / float64(s.TotalRequests) * 100
		})
		line, points, _ := plotter.NewLinePoints(pts)
		line.Color = colorBucket
		points.Color = colorBucket
		p.Add(line, points)
		p.Legend.Add("bucket", line, points)
	}

	p.Legend.Top = true
	p.X.Min = 0
	p.Y.Min = 0
	p.Y.Max = 100
	return p.Save(8*vg.Inch, 5*vg.Inch, filename)
}

func PlotRateLimitedComparison(stats []Stats, filename string) error {
	p := plot.New()
	p.Title.Text = "Rate Limited Requests Comparison"
	p.Y.Label.Text = "Rate Limited Requests"

	perminuteData, bucketData := splitByLimiter(stats)

	userSet := make(map[int]bool)
	for _, s := range stats {
		userSet[s.Users] = true
	}
	var userCounts []int
	for u := range userSet {
		userCounts = append(userCounts, u)
	}
	sort.Ints(userCounts)

	w := vg.Points(20)
	var perminuteVals, bucketVals plotter.Values

	for _, u := range userCounts {
		var pmVal float64
		for _, s := range perminuteData {
			if s.Users == u {
				pmVal = float64(s.RateLimited)
				break
			}
		}
		perminuteVals = append(perminuteVals, pmVal)

		var bVal float64
		for _, s := range bucketData {
			if s.Users == u {
				bVal = float64(s.RateLimited)
				break
			}
		}
		bucketVals = append(bucketVals, bVal)
	}

	if len(perminuteVals) > 0 {
		pmBars, _ := plotter.NewBarChart(perminuteVals, w)
		pmBars.Color = colorPerminute
		pmBars.Offset = -w / 2
		p.Add(pmBars)
		p.Legend.Add("perminute", pmBars)
	}

	if len(bucketVals) > 0 {
		bBars, _ := plotter.NewBarChart(bucketVals, w)
		bBars.Color = colorBucket
		bBars.Offset = w / 2
		p.Add(bBars)
		p.Legend.Add("bucket", bBars)
	}

	labels := make([]string, len(userCounts))
	for i, u := range userCounts {
		labels[i] = fmt.Sprintf("%d users", u)
	}
	p.NominalX(labels...)

	p.Legend.Top = true
	p.Y.Min = 0
	return p.Save(8*vg.Inch, 5*vg.Inch, filename)
}

func splitByLimiter(stats []Stats) (perminute, bucket []Stats) {
	for _, s := range stats {
		switch s.LimiterType {
		case "perminute":
			perminute = append(perminute, s)
		case "bucket":
			bucket = append(bucket, s)
		}
	}
	sort.Slice(perminute, func(i, j int) bool { return perminute[i].Users < perminute[j].Users })
	sort.Slice(bucket, func(i, j int) bool { return bucket[i].Users < bucket[j].Users })
	return
}

func makeXYPoints(stats []Stats, extractor func(Stats) (float64, float64)) plotter.XYs {
	pts := make(plotter.XYs, len(stats))
	for i, s := range stats {
		pts[i].X, pts[i].Y = extractor(s)
	}
	return pts
}
