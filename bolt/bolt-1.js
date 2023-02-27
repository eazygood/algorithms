/*
Write a function checking that the given string is valid. We consider a string
to be valid if all the characters of the string have exactly the same frequency.

Examples:
"aabbcc" is a valid string
"aabbccc" is an invalid string

"abab"

Check if the string is valid as it is (same condition as before) or if one character
at one position can be removed from the string so it will become valid.
*/


function checkFrequency(str) {
  let ans = true;
  if (str === "") {
    return ans;
  }
  
  const map = new Map();
  let count = 0;
  
  for (const char of str) {
    if (map.has(char)) {
        count = map.get(char)
		count = count + 1;
        
        map.set(char, count);
    } else  {
      count = 1;
      map.set(char, count);
    }
  }
  
  let before;
  let diff;

  map.forEach((char) => {
	  if (!before) {
		  before = char;

	  } else {
		diff = Math.abs(before - char);
        
		if (diff > 1) {
		  ans = false;
          return 
        }
	  }

  })
  
  return ans;
}


const areOccurrencesEqual = function(s) {
  let map = {};

  for (let i of s) {
    map[i] = map[i] + 1 || 1;
  }

  console.log(map);

  let arr = new Set(Object.values(map));
  console.log(arr);

  return arr.size === 1;
};

let test = "aabbcc"
test = "aaabbcc"
// console.log(checkFrequency(test)); 

console.log(areOccurrencesEqual(test));
