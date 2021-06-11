/**
 * @param {number} left
 * @param {number} right
 * @return {number}
 */
 var countPrimeSetBits = function(left, right) {
    const isPrime = (num) => {
        let s = Math.sqrt(num);
        for (let i = 2; i <= s; i++) {
            if (num % i === 0) {
                return false;
            }
        }
        
        return num > 1
    }
    
    const dec2binary = (num) => (num >> 0).toString(2);
    
    let res = 0;

    for (let i = left; i <= right; i++) {
        const num = dec2binary(i).split('').filter(bit => bit === '1').length
        
        if (isPrime(num)) {
            res++;
        }
    }
    
    return res;
};


/*
Input: left = 10, right = 15
Output: 5
Explanation:
10 -> 1010 (2 set bits, 2 is prime)
11 -> 1011 (3 set bits, 3 is prime)
12 -> 1100 (2 set bits, 2 is prime)
13 -> 1101 (3 set bits, 3 is prime)
14 -> 1110 (3 set bits, 3 is prime)
15 -> 1111 (4 set bits, 4 is not prime)
*/
