/**
 * @param {string} paragraph
 * @param {string[]} banned
 * @return {string}
 */
var mostCommonWord = function(paragraph, banned) {
    const map = {};

    for (let word of paragraph.toLowerCase().split(/\W+/)) {
        const w = word.replace(/[^a-zA-Z]/g, '')
        if (banned.includes(w) || w === '') {
            continue;
        }
        map[w] = (map[w] + 1) || 1
    }

    let temp = 0;
    let res = '';
    for (let w in map) {
        if (map[w] > temp) {
            temp = map[w];
            res = w
        }
    }

    return res;
};