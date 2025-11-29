function analyzeText(text) {
    // fail fast rather than handling edge cases throughout
    if (!text || typeof text !== 'string') {
        return {
            word_count: 0,
            average_word_length: 0.00,
            longest_words: [],
            word_frequency: {}
        };
    }

    // \s+ handles multiple spaces/tabs that split(' ') misses
    const words = text.toLowerCase()
        .split(/\s+/)
        .filter(word => word.length > 0);

    const wordCount = words.length;
    
    // parseFloat because toFixed returns string
    const totalLength = words.reduce((sum, word) => sum + word.length, 0);
    const averageLength = wordCount > 0 ? parseFloat((totalLength / wordCount).toFixed(2)) : 0.00;

    // find max once, then filter vs checking every word
    const maxLength = Math.max(...words.map(word => word.length));
    const longestWords = [...new Set(words.filter(word => word.length === maxLength))];

    // forEach cleaner than reduce for simple counting
    const wordFrequency = {};
    words.forEach(word => {
        wordFrequency[word] = (wordFrequency[word] || 0) + 1;
    });

    return {
        word_count: wordCount,
        average_word_length: averageLength,
        longest_words: longestWords,
        word_frequency: wordFrequency
    };
}

const exampleInput = "The quick brown fox jumps over the lazy dog the fox";
console.log("Example Input:", exampleInput);
console.log("Output:", JSON.stringify(analyzeText(exampleInput), null, 2));

module.exports = analyzeText;