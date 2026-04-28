package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"practice9/internal/retry"
	"sync/atomic"
	"time"
)

func main() {
	var count int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := atomic.AddInt32(&count, 1)
		if c <= 3 {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
		w.Write([]byte(`{"status":"success"}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := retry.ExecutePayment(ctx, server.URL)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Final status:", resp.StatusCode)
}