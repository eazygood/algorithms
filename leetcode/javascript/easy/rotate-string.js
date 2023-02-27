/**
 * @param {string} s
 * @param {string} goal
 * @return {boolean}
 */
var rotateString = function(s, goal) {
    let res = false;
  
    const traverse = (word) => {
        if (goal === word) {
            res =  true;
            return;
        }
        
        if (s === word) {
            return;
        }

        let s1 = '';
        let s2 = ''; 

        if (word === '') {
            s1 = s.substring(0,1);
            s2 = s.substring(1, s.length);
        } else {
            s1 = word.substring(0,1);
            s2 = word.substring(1, word.length);
        }

        traverse(s2 + s1);
    }

    traverse('');

}