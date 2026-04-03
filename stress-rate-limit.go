package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var (
		total       = flag.Int("n", 100, "total number of requests to send")
		concurrency = flag.Int("c", 10, "number of concurrent workers")
		url         = flag.String("url", "http://localhost:8080/", "URL to request")
		timeout     = flag.Duration("timeout", 5*time.Second, "per-request timeout")
	)
	flag.Parse()

	if *total <= 0 {
		fmt.Fprintln(os.Stderr, "-n must be > 0")
		os.Exit(2)
	}
	if *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "-c must be > 0")
		os.Exit(2)
	}
	if *concurrency > *total {
		*concurrency = *total
	}

	client := &http.Client{Timeout: *timeout}

	jobs := make(chan int)
	var wg sync.WaitGroup

	var ok2xx uint64
	var otherStatus uint64
	var errors uint64

	start := time.Now()

	worker := func() {
		defer wg.Done()
		for range jobs {
			req, err := http.NewRequest(http.MethodGet, *url, nil)
			if err != nil {
				atomic.AddUint64(&errors, 1)
				continue
			}

			resp, err := client.Do(req)
			if err != nil {
				atomic.AddUint64(&errors, 1)
				continue
			}
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()

			if resp.StatusCode >= 200 && resp.StatusCode <= 299 {
				atomic.AddUint64(&ok2xx, 1)
			} else {
				atomic.AddUint64(&otherStatus, 1)
			}
		}
	}

	wg.Add(*concurrency)
	for i := 0; i < *concurrency; i++ {
		go worker()
	}

	for i := 0; i < *total; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()

	dur := time.Since(start)
	reqPerSec := float64(*total) / dur.Seconds()

	fmt.Printf("url=%s\n", *url)
	fmt.Printf("total=%d concurrency=%d timeout=%s\n", *total, *concurrency, (*timeout).String())
	fmt.Printf("2xx=%d non-2xx=%d errors=%d\n", ok2xx, otherStatus, errors)
	fmt.Printf("duration=%s rps=%.2f\n", dur.Truncate(time.Millisecond), reqPerSec)
}
