package main
import ("fmt";"net/http";"os";"sort";"strconv";"strings";"sync";"time")
func main() {
	if len(os.Args) < 2 { fmt.Fprintln(os.Stderr,"Usage: http-bench <url> [concurrency] [requests]"); os.Exit(1) }
	url := os.Args[1]; concurrency := 10; requests := 100
	if len(os.Args) > 2 { concurrency, _ = strconv.Atoi(os.Args[2]) }
	if len(os.Args) > 3 { requests, _ = strconv.Atoi(os.Args[3]) }
	type result struct{ ms float64; status int; err bool }
	results := make(chan result, requests)
	done := make(chan bool)
	var mu sync.Mutex; var started int
	start := time.Now()
	for i := 0; i < concurrency; i++ {
		go func() {
			client := &http.Client{Timeout: 30 * time.Second}
			for {
				mu.Lock()
				if started >= requests { mu.Unlock(); done <- true; return }
				started++; mu.Unlock()
				s := time.Now()
				resp, err := client.Get(url)
				ms := float64(time.Since(s).Microseconds()) / 1000.0
				if err != nil { results <- result{ms, 0, true} }
				if resp != nil { s := resp.StatusCode; resp.Body.Close(); results <- result{ms, s, false} }
			}
		}()
	}
	// Wait for all to finish
	for i := 0; i < concurrency; i++ { <-done }
	close(results)
	duration := time.Since(start).Seconds()
	var times []float64; statusCount := make(map[int]int); fails := 0
	for r := range results {
		times = append(times, r.ms)
		if r.err { fails++ } else { statusCount[r.status]++ }
	}
	sort.Float64s(times)
	var total float64
	for _, v := range times { total += v }
	avg := total / float64(len(times))
	rps := float64(requests) / duration
	var p50, p90, p95, p99 float64
	if len(times) > 0 {
		p50 = percentile(times, 50); p90 = percentile(times, 90)
		p95 = percentile(times, 95); p99 = percentile(times, 99)
	}
	min, max := 0.0, 0.0
	if len(times) > 0 { min = times[0]; max = times[len(times)-1] }
	fmt.Printf(`{"url":"%s","requests":%d,"concurrency":%d,"duration_sec":%.2f,"rps":%.1f,"min_ms":%.1f,"max_ms":%.1f,"avg_ms":%.1f,"p50_ms":%.1f,"p90_ms":%.1f,"p95_ms":%.1f,"p99_ms":%.1f,"fails":%d,"statuses":{`, url, requests, concurrency, duration, rps, min, max, avg, p50, p90, p95, p99, fails)
	first := true
	for k, v := range statusCount { if !first { fmt.Print(",") }; first = false; fmt.Printf(`"%d":%d`, k, v) }
	fmt.Println(`}}`)
}
func percentile(data []float64, p int) float64 {
	if len(data) == 0 { return 0 }
	idx := int(float64(len(data)) * float64(p) / 100.0)
	if idx >= len(data) { idx = len(data) - 1 }
	return data[idx]
}
