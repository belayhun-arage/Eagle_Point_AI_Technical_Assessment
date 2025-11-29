# Rate Limiter in Go

A simple rate limiter that prevents users from making too many requests. Allows 5 requests per user every 60 seconds.

## What It Does

- Tracks requests by user ID
- Blocks requests when user exceeds 5 requests in 60 seconds
- Automatically resets after the time window passes
- Thread-safe for multiple users at once

## Run

```bash
go run main.go
```