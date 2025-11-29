package main

import (
	"fmt"
	"sync"
	"time"
)

type UserWindow struct {
	count     int       // avoid complex sliding window by just counting in fixed window
	windowStart time.Time // reset point reference to avoid checking every request timestamp
}

type RateLimiter struct {
	limit      int           
	window     time.Duration 
	users      map[string]*UserWindow // map for O(1) user lookup vs scanning arrays
	mutex      sync.RWMutex  // RWMutex allows concurrent reads for better performance
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:  limit,
		window: window,
		users:  make(map[string]*UserWindow), // pre-allocate to avoid runtime allocation
	}
}

func (rl *RateLimiter) Allow(userID string) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock() // defer ensures unlock even if panic occurs
	
	now := time.Now()
	
	userWindow, exists := rl.users[userID]
	if !exists {
		// allow first request immediately to avoid penalizing new users
		rl.users[userID] = &UserWindow{
			count:       1,
			windowStart: now,
		}
		return true
	}
	
	// check expiration before limit to ensure fresh window gets priority
	if now.Sub(userWindow.windowStart) >= rl.window {
		// reuse existing struct to avoid allocation instead of creating new one
		userWindow.count = 1
		userWindow.windowStart = now
		return true
	}
	
	// use >= instead of > because limit means "up to N requests"
	if userWindow.count >= rl.limit {
		return false
	}
	
	// increment after check to avoid race condition
	userWindow.count++
	return true
}

func (rl *RateLimiter) Cleanup() {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()
	
	now := time.Now()
	
	// delete during range, this prevents memory leaks from inactive users
	for userID, window := range rl.users {
		if now.Sub(window.windowStart) >= rl.window {
			delete(rl.users, userID)
		}
	}
}

func (rl *RateLimiter) GetStats() map[string]int {
	rl.mutex.RLock() // read-only lock allows multiple concurrent reads
	defer rl.mutex.RUnlock()
	
	stats := make(map[string]int)
	for userID, window := range rl.users {
		stats[userID] = window.count // copy values to avoid exposing internal state
	}
	return stats
}

func main() {
	limiter := NewRateLimiter(5, 60*time.Second)
	
	fmt.Println("Rate Limiter Demo: 5 requests per 60 seconds")
	fmt.Println("==========================================")
	
	userID := "user123"
	
	fmt.Println("\nTesting rapid requests:")
	for i := 0; i < 7; i++ { // 7 requests to exceed the 5-request limit
		if limiter.Allow(userID) {
			fmt.Printf("Request %d: ALLOWED\n", i+1)
		} else {
			fmt.Printf("Request %d: BLOCKED (rate limit exceeded)\n", i+1)
		}
		time.Sleep(100 * time.Millisecond) // prevent immediate execution to see timing
	}
	
	fmt.Printf("\nCurrent stats: %v\n", limiter.GetStats())
	
	fmt.Println("\nTesting with different user:")
	user2 := "user456" // different user should have separate limit
	for i := 0; i < 3; i++ {
		if limiter.Allow(user2) {
			fmt.Printf("User2 Request %d: ALLOWED\n", i+1)
		} else {
			fmt.Printf("User2 Request %d: BLOCKED\n", i+1)
		}
	}
	
	fmt.Printf("\nUpdated stats: %v\n", limiter.GetStats())
	
	fmt.Println("\nWaiting 3 seconds to simulate window reset...")
	
	// shorter window for demo because 60 seconds is too long to wait
	quickLimiter := NewRateLimiter(2, 3*time.Second)
	
	fmt.Println("\nUsing up the limit (2 requests per 3 seconds):")
	for i := 0; i < 3; i++ { // 3 requests to exceed 2-request limit
		if quickLimiter.Allow("testUser") {
			fmt.Printf("Request %d: ALLOWED\n", i+1)
		} else {
			fmt.Printf("Request %d: BLOCKED\n", i+1)
		}
	}
	
	fmt.Println("\nWaiting for 3-second window to reset...")
	time.Sleep(3 * time.Second) // wait for window to expire
	
	fmt.Println("\nAfter window reset:")
	if quickLimiter.Allow("testUser") {
		fmt.Println("Request after reset: ALLOWED (window reset worked!)")
	} else {
		fmt.Println("Request after reset: BLOCKED (something's wrong)")
	}
	
	fmt.Println("\nDemo completed!")
}