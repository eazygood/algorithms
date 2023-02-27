const assert = require('assert');

/*
Input  : n = 2
Output : 1

Input  : n = 9
Output : 34
*/


const fib = function(n) {
    if (n === 0) {
        return 0;
    }
    
    if (n === 1) {
        return 1;
    }

	return fib(n-1) + fib(n-2)
};

assert.equal(34, fib(9));
assert.equal(1, fib(2));