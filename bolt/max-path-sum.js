//brute force O(n^2)
function numberOfPaths(m, n)
{
 
	// If either given row number is first or
	// given column number is first
	if (m == 1 || n == 1)
		return 1;
	 
	// If diagonal movements are allowed then
	// the last addition is required.
	return numberOfPaths(m - 1, n) + numberOfPaths(m, n - 1);
}

// O(m*n) time
// O(n) space

function numberOfPaths2(m, n) {
	const dp = Array.from({length: n}, (_, i) => 0);
	dp[0] = 1;

	for (let i = 0; i < m; i++) {
		for (let j = 1; j < n; j++) {
			dp[j] += dp[j-1];
		}
	}

	return dp[n - 1];
}

function numberOfPaths3(m , n)
    {
        // We have to calculate m+n-2 C n-1 here
        // which will be (m+n-2)! / (n-1)! (m-1)!
        let path = 1;
        for (let i = n; i < (m + n - 1); i++) {
            path *= i;
            path = parseInt(path/(i - n + 1));
        }
        return path;
    }

console.log(numberOfPaths3(3, 3))

