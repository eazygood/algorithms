/**
 * @param {string} s
 * @return {boolean}
 */
var isValid = function (s) {
  const stack = [];
  const map = {
    '(': ')',
    '[': ']',
    '{': '}',
  };

  for (let i = 0; i < s.length; i++) {
    let c = s[i];
    if (map[c]) {
      stack.push(map[c]);
    } else if (c !== stack.pop()) {
      return false;
    }
  }

  return !stack.length;
};

var isValid2 = function (s) {
  let brackets = new Map();
  brackets.set('(', ')');
  brackets.set(')', '(');
  brackets.set('[', ']');
  brackets.set(']', '[');
  brackets.set('{', '}');
  brackets.set('}', '{');

  const openBrackets = ['(', '{', '['];
  const arr = s.split('');
  const stack = [];

  for (let i = 0; i < arr.length; i++) {
    if (openBrackets.includes(arr[i])) {
      stack.push(arr[i]);
    } else {
      let last = stack.pop();

      let a = brackets.get(last);
      if (a !== arr[i]) {
        return false;
      }
    }
  }

  return stack.length < 1;
};
