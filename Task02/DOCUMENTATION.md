# How I Built the Async Data Fetcher

## What I Had to Figure Out

Read the task: need a function that fetches data, retries on failure, waits 1 second between tries, uses async/await, and needs a mock API for testing.

## Step 1: Decided on the Function Signature

Started with: `fetchWithRetry(url, maxRetries)`

Why this way:
- URL first because it's always needed
- maxRetries second with default value of 3 (seemed reasonable)
- Kept it simple - no config objects or fancy options

## Step 2: Figured Out the Retry Loop

Had to think about this: if maxRetries = 3, how many total attempts?
- Initial try = 1 attempt
- Then 3 retries = 3 more attempts  
- Total = 4 attempts

So I used: `for (let attempt = 0; attempt <= maxRetries; attempt++)`

This was confusing at first but `attempt <= maxRetries` gives us the right number.

## Step 3: Handling the 1-Second Delay

Requirements said wait 1 second between retries. Key insight: don't wait after the last failure.

```javascript
if (attempt < maxRetries) {
    await sleep(1000);
}
```

If we're on the last attempt and it fails, just throw the error immediately.

## Step 4: Error Handling Strategy

Had two choices:
1. Just throw the last error
2. Create a new error with context

Went with #2 because debugging is easier:
```javascript
throw new Error(`Failed after ${maxRetries + 1} attempts. Last error: ${lastError.message}`);
```

This tells you both how many times it tried AND what the actual problem was.

## Step 5: Building the Mock API

Needed something that fails sometimes to test the retry logic. Decided on:
- 30% failure rate (fails often enough to test, but not too much)
- Random delay 100-500ms (feels like real network)
- Return fake but realistic data

```javascript
if (Math.random() < 0.3) {
    reject(new Error(`Network error fetching ${url}`));
}
```

## Step 6: Input Validation

Added checks for:
- URL must be a string and exist
- maxRetries can't be negative

Decided to fail fast with clear errors rather than try to "fix" bad input.

## Problems I Ran Into

**Counting attempts**: Initially had an off-by-one error. maxRetries=3 was giving me 3 total attempts instead of 4. Fixed by using `<= maxRetries` instead of `< maxRetries`.

**Sleep after last failure**: First version waited 1 second even after the final failure before throwing the error. Waste of time, so added the `if (attempt < maxRetries)` check.

**Error messages**: Originally just threw the raw API error. But if something fails after 4 attempts, you want to know it tried 4 times, not just see the last error.

## Why I Made These Specific Choices

**Logging**: Added console.log for each attempt because when you're debugging network issues, you need to see what's happening in real time.

**Sleep utility**: Could have used setTimeout directly, but making a separate sleep function is cleaner and reusable.

**Module exports**: Exported both functions so you can use the mock API in your own tests if needed.

**Auto-run example**: Added `if (require.main === module)` so you can run the file directly to see it work.

## Reference

See related discussion: [JavaScript Secrets: How to Implement Retry Logic Like a Pro](https://dev.to/officialanurag/javascript-secrets-how-to-implement-retry-logic-like-a-pro-g57)