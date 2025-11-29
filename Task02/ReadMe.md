# Async Data Fetcher with Retry

JavaScript function that fetches data with automatic retry logic when things go wrong.

## Usage

```javascript
const { fetchWithRetry } = require('./asyncDataFetcher');

try {
    const data = await fetchWithRetry('https://api.example.com/data', 3);
    console.log(data);
} catch (error) {
    console.error('All retries failed:', error.message);
}
```

## Features

- Fetches data from URLs using async/await
- Automatically retries on failure (configurable max attempts)
- Waits 1 second between retries
- Throws descriptive error after all retries exhausted
- Includes mock API for testing

## Run

```bash
node asyncDataFetcher.js
```