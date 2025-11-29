# Text Analyzer

JavaScript function that analyzes text and returns word statistics.

## Usage

```javascript
const analyzeText = require('./i');

const result = analyzeText("The quick brown fox jumps over the lazy dog");
console.log(result);
```

Output:
```javascript
{
  word_count: 9,
  average_word_length: 3.67,
  longest_words: ["quick", "brown", "jumps"],
  word_frequency: { "the": 2, "quick": 1, "brown": 1, ... }
}
```

## Features

- Word count
- Average word length (2 decimal places)
- Longest words (handles ties)
- Word frequency (case-insensitive)

## Run

```bash
node textAnalyzer.js
```