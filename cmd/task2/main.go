package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
	"practice9/internal/idempotency"
)

func main() {
	store := idempotency.NewStore()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Processing started")
		time.Sleep(2 * time.Second)
		w.Write([]byte(`{"status":"paid","amount":1000}`))
	})

	mux := http.NewServeMux()
	mux.Handle("/", idempotency.Middleware(store, handler))

	server := &http.Server{
		Addr: ":8081",
		Handler: mux,
	}
	go func() {
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
	time.Sleep(1 * time.Second)

	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			req, _ := http.NewRequest("GET", "http://localhost:8081/", nil)
			req.Header.Set("Idempotency-Key", "abc-123")

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			fmt.Println("Status:", resp.StatusCode)
		}()
	}

	wg.Wait()
}