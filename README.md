# Go SQS

A lightweight, Redis-backed message queue service inspired by Amazon SQS, built with Go. The project focuses on simplicity, reliability, and scalability while providing the core features of a distributed message queue.

## Features

* Create and manage multiple queues
* Send messages to a queue
* Receive messages with visibility timeout
* Delete messages after successful processing
* Dead Letter Queue (DLQ) support
* Long polling for efficient message consumption
* Redis-backed storage
* Concurrent workers using Go goroutines
* RESTful HTTP API
* Docker support
* Easy to extend and production-ready architecture

## Tech Stack

* **Language:** Go
* **Storage:** Redis
* **HTTP:** net/http
* **Concurrency:** Goroutines & Channels
* **Serialization:** JSON

## Project Structure

```text
.
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── api/
│   │   ├── handler/
│   │   └── router/
│   │
│   ├── queue/
│   │   ├── client.go
│   │   ├── message.go
│   │   └── visibility.go
│   │   └── dlq.go
│   │   └── errors.go
│   │   └── queue.go
│   │   └── metadata.go
│   │
│   └── util/
│       └── util.go
│
├── docker-compose.yml
├── go.mod
└── README.md
```

## Architecture

```text
             Producer
                 │
                 ▼
          HTTP REST API
                 │
                 ▼
          Queue Service
                 │
        ┌────────┴────────┐
        ▼                 ▼
   Redis Queue      Dead Letter Queue
        │
        ▼
     Consumer
```

## Queue Flow

1. Create a queue.
2. Producer sends messages to the queue.
3. Consumer receives available messages.
4. Message becomes invisible for a configurable visibility timeout.
5. Consumer successfully processes the message.
6. Consumer deletes the message.
7. If processing repeatedly fails, the message is moved to the Dead Letter Queue.

## Planned API

### Create Queue

```
POST /queues
```

### List Queues

```
GET /queues
```

### Send Message

```
POST /queues/{queue}/messages
```

### Receive Messages

```
GET /queues/{queue}/messages
```

### Delete Message

```
DELETE /queues/{queue}/messages/{receiptHandle}
```

### Dead Letter Queue

```
GET /queues/{queue}/dlq
```

## Core Concepts

### Queue

A logical container that stores messages waiting to be processed.

### Message

A payload sent by a producer and consumed by one or more workers.

### Visibility Timeout

After a consumer receives a message, it becomes temporarily invisible to other consumers. If it is not deleted before the timeout expires, it becomes available again.

### Receipt Handle

A unique identifier returned when a message is received. It is required to delete the message.

### Dead Letter Queue (DLQ)

Messages that exceed the maximum retry count are automatically moved to the DLQ for later inspection.

## Future Enhancements

* FIFO queues
* Standard queues
* Delay queues
* Batch send/receive/delete
* Message deduplication
* Queue metrics
* Authentication & authorization
* Rate limiting
* Message expiration (TTL)
* Priority queues
* WebSocket monitoring dashboard
* Prometheus metrics
* Distributed workers
* Persistence and recovery
* Kubernetes deployment

## Running Locally

### Start Redis

```bash
docker compose up -d
```

### Run the server

```bash
go run ./cmd/server
```

## Goals

This project is built to explore the design and implementation of a distributed message queue similar to Amazon SQS while leveraging Go's concurrency model and Redis for fast, reliable message storage.

## License

MIT
