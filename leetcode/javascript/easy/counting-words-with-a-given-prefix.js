/**
 * @param {string[]} words
 * @param {string} pref
 * @return {number}
 */
const prefixCount = function(words, pref) {
    let count = 0;

    let map = {};

    for (let word of words) {
        if (word.startsWith(pref)){
            count++;
        }
    }

    return count;
};