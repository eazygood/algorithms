/**
 * @param {string} s
 * @return {string}
 */
const reverseWords = function(s) {
    return s.split(' ').filter(w => w !== '').reverse().join(' ')
    // let left =0;
    // let right = s.length-1;

    // while (right > left) {

    //     const tmp = s[left];
    //     s[left] = s[right]
    //     s[right] = tmp;

    //     // console.log(s[right]);

    //     left++;
    //     right--;
    // }

    // // console.log(s);

    // return s.join(' ');
};