/**
 * @param {string} s
 * @param {string} p
 * @return {number[]}
 */
const findAnagrams = function(s, p) {
    let map = {};

    for (let c of p) {
        map[c] = (map[c] || 0) + 1
    }

    let r = 0;
    let l = 0;
    let count = 0;
    const res = [];

    while (r < s.length) {
       if (map[s[r]] > 0) {
            count++
        }

        map[s[r]]--;
        r++;

        if (count === p.length) {
            res.push(l);
        }

        if (r - l === p.length) {
            if (map[s[l]] >= 0) {
                count--;
            }
            map[s[l]]++;
            l++;
        }

        
    }

    return res;
};

/**
 * @param {string} s
 * @param {string} p
 * @return {number[]}
 */
const findAnagrams3 = function(s, p) {
    let map = {};

    for (let c of p) {
        map[c] = (map[c] || 0) + 1
    }

    // initialize window pointers and the total number of chars needed to form an anagram.
    let right = 0;
    let left = 0;
    let count = 0;
    const result = [];

    // start sliding the window
    while (right < s.length) {

        // if the current char is found in p and is currently needed (meaning that its value in map is bigger than 0), 
        // then decrease the count which is the total number of chars that are needed and that still haven't been found.
       if (map[s[right]] > 0) {
            count++
        }

        // decrease the needed amount for the current char and move the window's right end one step forward.
        map[s[right]]--;
        right++;

        // if the count is 0, this means that there is an anagram starting at the left index so push left into the output array.
        if (count === p.length) {
            result.push(left);
        }

        // at first, the window will increase its length by taking steps forward with its right end.
        // after the window length reaches p's length for the first time,
		// the window will start moving forward like a caterpillar with the left end moving first. 
        if (right - left === p.length) {
            // if the char left behind was a needed char, increase the total number of chars currently needed to form an anagram.
            if (map[s[left]] >= 0) {
                count--;
            }

            // the lines below are the most important to understand: 
            // every time a needed char is left behind (outside the window) as the window moves forward to search the rest of the string, 
            // increment that char's value in the map object (restore the need for that char for the window's future reference).
            map[s[left]]++;
            left++;
        }

        
    }

    return result;
};

const findAnagrams2 = function(s, p) {
    const res = [];
    let n = p.length;
    let start = 0;
    let end = n;
    p = p.split('').sort();

    for (let i = 0; i < s.length; i++) {
        let sub = s.substring(start, end);
        sub = sub.split('').sort();
        // console.log(sub, p);
        if (isAnagram(sub,p)) {
            res.push(i);
        }
        start++;
        end++;
    }

    return res;
};

function isAnagram(a, b) {
    let n1 = a.length;
    let n2 = b.length;

    if (n1 !== n2) {
        return false;
    }

    // console.log(a,b);

    // n1.sort();
    // n2.sort();

    for (let i = 0; i < n1; i++) {
        if (a[i] !== b[i]) {
            return false;
        }
    }

    return true;
}