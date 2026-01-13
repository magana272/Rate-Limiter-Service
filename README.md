# Rate Limiter Service

A Go-based rate limiting middleware that protects backend services from excessive requests.

## Features

- **Per-Minute Rate Limiting** - Fixed window algorithm resetting every 60 seconds
- **Token Bucket Rate Limiting** - Tokens replenish at configurable rate with burst capacity
- **Redis Storage** - Persistent rate limit tracking across restarts
- **Atomic Operations** - Race-condition-free token consumption using Redis transactions
- **Reverse Proxy** - Forwards allowed requests to backend services
- **Docker Support** - Full containerized deployment with docker-compose
- **Load Testing** - Built-in load test tool with CSV scenarios and result plotting

## System Architecture

            +-------------+     +------------------+     +-------------+
            |   Client    |---->|   Rate Limiter   |---->|   Backend   |
            |  (Browser/  |     |   (Go Service)   |     |   Service   |
            |   App/API)  |<----|                  |<----|             |
            +-------------+     +------------------+     +-------------+
                                        |
                                        v
                                +------------------+
                                |  Storage Layer   |
                                | (Memory / Redis) |
                                +------------------+

## Request Flow

            Client Request
                  |
                  v
            +------------------+
            | Extract Client   |
            | Identifier       |
            +------------------+
                  |
                  v
            +------------------+
            | Check Whitelist/ |---> [Whitelisted] ---> Forward Request
            | Blacklist        |---> [Blacklisted] ---> Return 403
            +------------------+
                  |
                  v [Normal]
            +------------------+
            | Get Current      |
            | Request Count    |
            +------------------+
                  |
                  v
            +------------------+
            | Count < Limit?   |---> [No] ---> Return 429 + Retry-After
            +------------------+
                  |
                  v [Yes]
            +------------------+
            | Increment Count  |
            | Forward Request  |
            +------------------+
                  |
                  v
            +------------------+
            | Add Rate Limit   |
            | Headers          |
            +------------------+
                  |
                  v
            Return Response


## Quick Start

### Prerequisites

- Docker and Docker Compose
- Go 1.24+ (for local development)

### Run with Docker

```bash
# Start all services
docker-compose up -d

# Run load tests
docker-compose --profile test run --rm loadtest

```

```bash 
## Configuration
Edit config.yaml:
server:
  host: "localhost"
  listen_port: "8080"

resources:
  - name: Server1
    endpoint: /v1/{username}/keys/{key}
    destination_url: "http://localhost:9001"
```

## Rate Limiter Types
![Alt text for the image](/results/latency_vs_users.png)
**Per-Minute (-type perminute)**
- 10 requests per user per minute
- Tokens reset after 60 seconds of inactivity
- Returns Retry-After header when limited

**Token Bucket**

- 10 token capacity per user
- 1 token added per second
- Allows bursting up to capacity
- API Usage

## API Usage



```bash 
# Make a request (user must exist in Redis)
curl http://localhost:8080/v1/user_00001/keys/mykey

# Response when rate limited
HTTP/1.1 429 Too Many Requests
Retry-After: 45
```

## Load Testing
![Alt text for the image](results/success_ratio_vs_users.png)
Configure scenarios in test_scenarios.csv

```raw 
limiter_type,users,requests,tokens,concurrent,token_rate
perminute,100,20,10,50,1
bucket,100,20,10,50,1
```
## Development:
```bash 
docker-compose --profile test run --rm loadtest
```

## Run tests:
```bash 
docker-compose --profile test run --rm loadtest
```
