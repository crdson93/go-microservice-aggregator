FROM golang:1.25 AS builder

WORKDIR /app
COPY go.mod .

RUN go mod tidy

COPY *.go .

RUN CGO_ENABLED=0 GOOS=linux go build -o /opt/microservice-aggregator

FROM alpine:latest

COPY --from=builder /opt/microservice-aggregator /opt/microservice-aggregator

EXPOSE 8085
CMD ["/opt/microservice-aggregator"]
