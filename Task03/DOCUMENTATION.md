# How I Built the Rate Limiter in Go

## What I Had to Figure Out

Task: Build a rate limiter that allows 5 requests per user every 60 seconds. Track by user ID, block when exceeded, auto-reset after window.

## Step 1: Deciding on the Data Structure

Had to think about what to store for each user:
- How many requests they've made
- When their current window started

Created `UserWindow` struct:
```go
type UserWindow struct {
    count       int       // requests in current window
    windowStart time.Time // when window started
}
```

Simple and tracks exactly what I need.

## Step 2: Choosing the Rate Limiting Algorithm

Considered a few options:
1. **Fixed Window**: Reset everyone at the same time (like every minute on the clock)
2. **Sliding Window**: Complex, tracks every request timestamp
3. **Sliding Window Counter**: Per-user windows that reset individually

Went with #3 (sliding window counter per user) because:
- Each user gets their own 60-second window
- Simple to implement
- More fair than fixed window
- Less complex than full sliding window

## Step 3: Handling Concurrency

Go programs are concurrent by default, so multiple goroutines could call `Allow()` simultaneously.

Used `sync.RWMutex`:
- `Lock()` for writes (updating user counts)
- `RLock()` for reads (in GetStats)

Considered channels but mutex is simpler for this use case.

## Step 4: The Core Algorithm Logic

```go
func (rl *RateLimiter) Allow(userID string) bool {
    // 1. Get current time
    // 2. Find user's window (or create new one)
    // 3. Check if window expired -> reset if so
    // 4. Check if over limit -> block if so  
    // 5. Increment count and allow
}
```

Key insight: Check window expiration BEFORE checking the limit.

## Step 5: Memory Management

Problem: Users who don't make requests for a while will stay in memory forever.

Solution: Added `Cleanup()` method to remove expired users.
```go
func (rl *RateLimiter) Cleanup() {
    // Remove users whose windows expired
}
```

In production, you'd run this periodically with a timer.

## Problems I Ran Into

**Window Reset Logic**: Initially had a bug where expired windows weren't being reset properly. The issue was checking the limit before checking expiration.

Fixed by reordering:
```go
// WRONG order:
if userWindow.count >= rl.limit { return false }
if windowExpired { reset }

// RIGHT order:  
if windowExpired { reset }
if userWindow.count >= rl.limit { return false }
```

**First Request Edge Case**: New users need special handling since they don't exist in the map yet. 

Solution: Check if user exists, create new window if not.

**Time Calculations**: Go's `time.Sub()` returns a `Duration`, need to compare with window duration using `>=` not `>`.

## Why I Made These Specific Choices

**Struct Design**: Kept `UserWindow` simple with just the essential data. Could have added more metadata but YAGNI.

**Method Names**: `Allow()` is clear and common in rate limiter APIs. Returns bool for easy if/else usage.

**Error Handling**: Chose not to return errors since there aren't really any error conditions. Rate limiting is a yes/no decision.

**Stats Method**: Added `GetStats()` for debugging and monitoring. Helps understand what the limiter is doing.

**Demo Code**: Made the example comprehensive with multiple scenarios:
- Hit the limit
- Different users  
- Window reset demonstration
- Different time windows

## Testing Strategy

Built the demo to test all the important scenarios:
1. **Normal usage**: Make requests under the limit
2. **Limit exceeded**: Make more than 5 requests quickly  
3. **Multiple users**: Ensure isolation between users
4. **Window reset**: Verify requests allowed after window expires

Used shorter windows (3 seconds) in demo so you don't have to wait 60 seconds to see the reset.

## What I Would Add in Production

**Background Cleanup**: Timer to automatically call `Cleanup()` every few minutes.

**Metrics**: Count blocked vs allowed requests for monitoring.

**Configurable Limits**: Allow different limits per user type (premium vs free users).

**Persistence**: Save state to Redis so limits survive server restarts.

**Rate Limit Headers**: Return headers telling clients their remaining quota.

## Reference

See related discussion: [Adding API Rate Limiting to Your Go API](https://dev.to/neelp03/adding-api-rate-limiting-to-your-go-api-3fo8)