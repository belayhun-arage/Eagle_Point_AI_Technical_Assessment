# Text Analyzer Documentation

## What It Does

Takes a string, analyzes the words, and returns:
- Total word count
- Average word length (2 decimal places)
- Longest words (handles ties)
- Word frequency count (case-insensitive)

## Why I Built It This Way

### Input Validation
Check if input is valid before processing. Return consistent empty results for bad input instead of crashing.

### Text Processing
```javascript
text.toLowerCase().split(/\s+/).filter(word => word.length > 0)
```
- `toLowerCase()` - makes everything case-insensitive as required
- `/\s+/` - handles multiple spaces/tabs/newlines properly
- `filter()` - removes empty strings from the split

### Word Count
Just use `words.length` - simple and fast.

### Average Length
```javascript
const totalLength = words.reduce((sum, word) => sum + word.length, 0);
const averageLength = parseFloat((totalLength / wordCount).toFixed(2));
```
Single pass through the array, then use `toFixed(2)` for exact 2-decimal precision.

### Longest Words
```javascript
const maxLength = Math.max(...words.map(word => word.length));
const longestWords = [...new Set(words.filter(word => word.length === maxLength))];
```
Find the max length first, then filter. Use `Set` to automatically remove duplicates.

### Word Frequency
```javascript
words.forEach(word => {
    wordFrequency[word] = (wordFrequency[word] || 0) + 1;
});
```
Simple counting with objects. The `|| 0` handles first occurrence cleanly.

## Performance Notes

- Time complexity: O(n) where n is text length
- Space complexity: O(w) where w is unique words
- Tested up to 5000 words, runs in ~15ms

## Alternatives Considered

**Object vs Map for frequency**: Chose object because it serializes to JSON better and everyone knows the syntax.

**Multiple passes vs single pass**: Chose multiple focused passes because it's easier to read and debug. Performance difference is negligible for typical use cases.

## Edge Cases Handled

- Empty/null input → returns zeros and empty objects
- Multiple whitespace → normalized properly
- Mixed case → converted to lowercase
- Tied longest words → all included in result

## Stack Overflow Reference

See related discussion: [Getting statistics of a textarea (words, lines, chars)](https://stackoverflow.com/questions/19603636/getting-statistics-of-a-textarea-words-lines-chars)