# Go Microservice Aggregator

A simple concurrent Go microservice that aggregates data from multiple mock services using goroutines, channels, and context timeouts.

## Features
- Parallel API simulation using goroutines
- Safe communication via channels
- Context-based timeouts and cancellation
- JSON aggregation response
- Dockerfile for containerized deployment

## Run locally
```bash
go run main.go

## Run with Docker
docker build -t go-aggregator .
docker run -p 8080:8080 go-aggregator