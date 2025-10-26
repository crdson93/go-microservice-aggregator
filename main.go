package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Define a structure to hold each mock service's result
type Result struct {
	Name string      `json:"name"`
	Data interface{} `json:"data"`
	Err  string      `json:"error,omitempty"`
}

// Define Prometheus metrics
var (
	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "aggregate_request_duration_seconds",
			Help:    "Duration of aggregate requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service"},
	)

	requestErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "aggregate_request_errors_total",
			Help: "Total number of failed requests by service",
		},
		[]string{"service"},
	)
)

func init() {
	// Register Prometheus metrics
	prometheus.MustRegister(requestDuration)
	prometheus.MustRegister(requestErrors)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/aggregate", aggregateHandler)
	mux.Handle("/metrics", promhttp.Handler())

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
	start := time.Now()
	reqID := fmt.Sprintf("%d", rand.Int63()) // simple random request ID
	log.Printf("[req:%s] Incoming request from %s", reqID, r.RemoteAddr)

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	serviceNames := []string{"users", "transactions", "notifications"}
	resultsCh := make(chan Result, len(serviceNames))

	// Launch concurrent fetches
	for _, name := range serviceNames {
		go func(svc string) {
			svcStart := time.Now()
			data, err := fetchMockService(ctx, svc)

			duration := time.Since(svcStart).Seconds()
			requestDuration.WithLabelValues(svc).Observe(duration)

			res := Result{Name: svc, Data: data}
			if err != nil {
				res.Err = err.Error()
				requestErrors.WithLabelValues(svc).Inc()
				log.Printf("[req:%s] %s failed: %v", reqID, svc, err)
			} else {
				log.Printf("[req:%s] %s completed in %.2fs", reqID, svc, duration)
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
			log.Printf("[req:%s] request timed out", reqID)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
	log.Printf("[req:%s] Aggregation complete in %.2fs", reqID, time.Since(start).Seconds())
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
