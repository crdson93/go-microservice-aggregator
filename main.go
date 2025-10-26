package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

// Define a structure to hold each mock service's result
type Result struct {
	Name string      `json:"name"`
	Data interface{} `json:"data"`
	Err  string      `json:"error,omitempty"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/aggregate", aggregateHandler)

	server := &http.Server{
		Addr:         ":8085",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server running on :8085")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

func aggregateHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	serviceNames := []string{"users", "transactions", "notifications"}
	resultsCh := make(chan Result, len(serviceNames))

	// Launch concurrent fetches
	for _, name := range serviceNames {
		go func(svc string) {
			data, err := fetchMockService(ctx, svc)
			res := Result{Name: svc, Data: data}
			if err != nil {
				res.Err = err.Error()
			}
			resultsCh <- res
		}(name)
	}

	var results []Result
	for i := 0; i < len(serviceNames); i++ {
		select {
		case res := <-resultsCh:
			results = append(results, res)
		case <-ctx.Done():
			results = append(results, Result{
				Name: "timeout",
				Err:  "one or more services timed out",
			})
		case <-ctx.Done():
			// mark already-received results
			got := make(map[string]bool, len(results))
			for _, r := range results {
				got[r.Name] = true
			}

			// append a timeout result for each service that hasn't responded yet
			for _, svc := range serviceNames {
				if !got[svc] {
					results = append(results, Result{
						Name: svc,
						Err:  "request timed out",
					})
				}
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(results)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

// Mock function simulating network calls
func fetchMockService(ctx context.Context, name string) (interface{}, error) {
	// Simulate variable latency (0.5–2.5s)
	delay := time.Duration(500+rand.Intn(2000)) * time.Millisecond
	select {
	case <-time.After(delay):
		return fmt.Sprintf("%s service data", name), nil
	case <-ctx.Done():
		return nil, fmt.Errorf("request to %s cancelled", name)
	}
}
