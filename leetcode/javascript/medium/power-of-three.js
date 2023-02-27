/**
 * @param {number} n
 * @return {boolean}
 */
var isPowerOfThree = function(n) {
    let p = Math.log10(n) / Math.log10(3)

    return p - Math.floor(p) === 0
};

/**
 * @param {number} n
 * @return {boolean}
 */
var isPowerOfThree2 = function(n) {
    if (n < 0) {
        return false
    }
    const biggest32 = 3**20;
    return n != 0 && biggest32 % n === 0
};