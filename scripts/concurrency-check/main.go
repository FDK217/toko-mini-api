// Command concurrency-check mengirim N permintaan POST /orders secara
// benar-benar bersamaan (semua goroutine menunggu satu gerbang yang sama),
// lalu merangkum jumlah respons per status HTTP.
//
// Contoh:
//
//	go run ./scripts/concurrency-check -n 2 -product 1 -qty 7
//	go run ./scripts/concurrency-check -n 10 -product 2 -qty 1
package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type result struct {
	status int
	body   string
	err    error
}

func main() {
	baseURL := flag.String("url", "http://localhost:8080", "base URL API")
	productID := flag.Int64("product", 1, "product_id yang dipesan")
	quantity := flag.Int("qty", 1, "quantity per permintaan")
	total := flag.Int("n", 2, "jumlah permintaan bersamaan")
	flag.Parse()

	if *total < 1 {
		fmt.Fprintln(os.Stderr, "-n harus >= 1")
		os.Exit(2)
	}

	payload := fmt.Sprintf(`{"product_id":%d,"quantity":%d}`, *productID, *quantity)
	client := &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        200,
			MaxIdleConnsPerHost: 200,
			MaxConnsPerHost:     200,
		},
	}

	// Siapkan semua request terlebih dahulu.
	requests := make([]*http.Request, *total)
	for i := range requests {
		req, err := http.NewRequest(http.MethodPost, *baseURL+"/orders", strings.NewReader(payload))
		if err != nil {
			fmt.Fprintf(os.Stderr, "gagal membuat request: %v\n", err)
			os.Exit(1)
		}
		req.Header.Set("Content-Type", "application/json")
		requests[i] = req
	}

	start := make(chan struct{})
	results := make(chan result, *total)
	var wg sync.WaitGroup

	for _, req := range requests {
		wg.Add(1)
		go func(req *http.Request) {
			defer wg.Done()
			<-start // semua menunggu gerbang yang sama
			resp, err := client.Do(req)
			if err != nil {
				results <- result{err: err}
				return
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)
			results <- result{status: resp.StatusCode, body: strings.TrimSpace(string(body))}
		}(req)
	}

	close(start) // lepaskan seluruh permintaan hampir bersamaan
	wg.Wait()
	close(results)

	counts := map[int]int{}
	networkErrors := 0
	for res := range results {
		if res.err != nil {
			networkErrors++
			fmt.Printf("ERROR: %v\n", res.err)
			continue
		}
		counts[res.status]++
		fmt.Printf("HTTP %d %s\n", res.status, res.body)
	}

	statuses := make([]int, 0, len(counts))
	for status := range counts {
		statuses = append(statuses, status)
	}
	sort.Ints(statuses)

	fmt.Println("--- ringkasan ---")
	for _, status := range statuses {
		fmt.Printf("%d: %d\n", status, counts[status])
	}
	if networkErrors > 0 {
		os.Exit(1)
	}
}
