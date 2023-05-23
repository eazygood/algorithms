/**
 * @param {string} s1
 * @param {string} s2
 * @return {boolean}
 * 
 * Time O(n)
 * Space O(n)
 * https://leetcode.com/problems/permutation-in-string/solutions/1761929/easy-js-sliding-window-o-n-commented/
 */
const checkInclusion = function(s1, s2) {
    if (s1.length > s2.length) false;

    const map = {};

    for (let s of s1) {
        map[s] = map[s] + 1 || 1;
    }

    let left = 0;
    let right =0;
    let requiredLength = s1.length;


    while (right < s2.length) {
        if (map[s2[right]] > 0) {
            requiredLength--;
        }

        map[s2[right]] -= 1;
        right++;

        if (requiredLength === 0) {
            return true;
        }

        if (right - left === s1.length) {
            if (map[s2[left]] >= 0) {
                requiredLength++;
            }

            map[s2[left]] += 1;

            left++;
        }
    }

    return false
};