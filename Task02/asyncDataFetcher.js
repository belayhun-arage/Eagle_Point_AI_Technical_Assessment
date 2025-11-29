// Mock API function that simulates network calls with random failures
function mockApiCall(url) {
    return new Promise((resolve, reject) => {
        // Simulate network delay (100-500ms)
        const delay = Math.random() * 400 + 100;
        
        setTimeout(() => {
            // 30% chance of failure to test retry logic
            if (Math.random() < 0.3) {
                reject(new Error(`Network error fetching ${url}`));
            } else {
                resolve({ 
                    data: `Success data from ${url}`,
                    timestamp: new Date().toISOString(),
                    status: 200 
                });
            }
        }, delay);
    });
}

// Sleep utility for delays between retries
function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

async function fetchWithRetry(url, maxRetries = 3) {
    // Validate inputs to fail fast on bad params
    if (!url || typeof url !== 'string') {
        throw new Error('URL is required and must be a string');
    }
    
    if (maxRetries < 0) {
        throw new Error('Max retries must be non-negative');
    }

    let lastError;
    
    // Try initial request + retries (total attempts = maxRetries + 1)
    for (let attempt = 0; attempt <= maxRetries; attempt++) {
        try {
            console.log(`Attempt ${attempt + 1}/${maxRetries + 1}: Fetching ${url}`);
            
            const result = await mockApiCall(url);
            console.log(`Success on attempt ${attempt + 1}`);
            return result;
            
        } catch (error) {
            lastError = error;
            console.log(`Attempt ${attempt + 1} failed: ${error.message}`);
            
            // Don't wait after the last attempt
            if (attempt < maxRetries) {
                console.log('Waiting 1 second before retry...');
                await sleep(1000); // 1 second delay as specified
            }
        }
    }
    
    // All attempts failed, throw the last error with context
    throw new Error(`Failed after ${maxRetries + 1} attempts. Last error: ${lastError.message}`);
}

// Example usage and testing
async function runExample() {
    try {
        console.log('=== Testing Async Data Fetcher ===');
        
        const result = await fetchWithRetry('https://api.example.com/data', 3);
        console.log('Final result:', result);
        
    } catch (error) {
        console.error('All retries failed:', error.message);
    }
}

// Auto-run example when file is executed directly
if (require.main === module) {
    runExample();
}

module.exports = { fetchWithRetry, mockApiCall };