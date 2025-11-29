# EaglepointAI Assessment Tasks

## Task 1: Text Analyzer (JavaScript)

Analyzes text and returns word statistics.

**Run:**
```bash
cd Task01
node textAnalyzer.js
```

**Features:**
- Word count
- Average word length (2 decimal places) 
- Longest words (handles ties)
- Word frequency (case-insensitive)

---

## Task 2: Async Data Fetcher (JavaScript)

Fetches data with retry logic for failed requests.

**Run:**
```bash
cd Task02
node asyncDataFetcher.js
```

**Features:**
- Async/await implementation
- Configurable retry attempts (default: 3)
- 1-second delay between retries
- Mock API with random failures for testing

---

## Task 3: Rate Limiter (Go)

Prevents users from exceeding request limits.

**Run:**
```bash
cd Task03
go run main.go
```

**Features:**
- 5 requests per 60-second window per user
- User ID tracking
- Automatic window reset
- Thread-safe for concurrent use

---

Each task folder contains:
- **Code file** - Implementation with professional comments
- **ReadMe.md** - Quick usage guide
- **DOCUMENTATION.md** - Detailed decision process and thought steps

## Requirements

- **Task 1 & 2**: Node.js
- **Task 3**: Go programming language