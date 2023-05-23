/**
 * @param {string} s
 * @return {number}
 */
const lengthOfLongestSubstring = function(s) {
    let set = new Set();
    let res = 0;
    let left = 0;

    for (let r = 0; r < s.length; r++) {
        while (set.has(s[r])) {
            set.delete(s[left]);
            left += 1;
        }

        set.add(s[r])
        res = Math.max(res, r - left + 1)
    }

    return res
};

/**
 * @param {string} s
 * @return {number}
 */
var lengthOfLongestSubstring2 = function(s) {
    // Create a Set to store the characters in the substring
  let chars = new Set();

  // Initialize variables for the start and end of the substring
  let start = 0;
  let end = 0;

  // Initialize variable for the maximum length seen so far
  let maxLen = 0;

  // Loop through the string
  while (end < s.length) {
    // If the character is not in the Set, add it and update maxLen
    if (!chars.has(s[end])) {
      chars.add(s[end]);
      end++;
      maxLen = Math.max(maxLen, end - start);
    } 
    // If the character is in the Set, remove the first character
    // of the substring and update the start of the substring
    else {
      chars.delete(s[start]);
      start++;
    }
  }

  return maxLen;
};
Console
