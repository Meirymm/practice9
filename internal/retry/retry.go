package retry

import (
	"context"
	"math"
	"math/rand"
	"net/http"
	"time"
	"fmt"
)

func IsRetryable(resp *http.Response, err error) bool {
	if err != nil {
		return true
	}
	if resp == nil {
		return false
	}

	switch resp.StatusCode {
	case 429, 500, 502, 503, 504:
		return true
	case 401, 404:
		return false
	default:
		return false
	}
}

func CalculateBackoff(attempt int) time.Duration {
	base := 500 * time.Millisecond
	max := 5 * time.Second

	backoff := base * time.Duration(math.Pow(2, float64(attempt)))
	if backoff > max {
		backoff = max
	}

	jitter := time.Duration(rand.Int63n(int64(backoff)))
	return jitter
}

func ExecutePayment(ctx context.Context, url string) (*http.Response, error) {
	client := &http.Client{}
	var resp *http.Response
	var err error

	for attempt := 0; attempt < 5; attempt++ {

		if ctx.Err() != nil {
			fmt.Println("Context canceled")
			return nil, ctx.Err()
		}

		req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
		resp, err = client.Do(req)
		if err == nil && resp.StatusCode == 200 {
			fmt.Printf("Attempt %d: Success!\n", attempt+1)
			return resp, nil
		}
		fmt.Printf("Attempt %d failed\n", attempt+1)
		if !IsRetryable(resp, err) {
			fmt.Println("Not retryable error")
			return resp, err
		}
		delay := CalculateBackoff(attempt)
		fmt.Printf("Waiting %v before next retry...\n", delay)
		time.Sleep(delay)
	}

	return resp, err
}