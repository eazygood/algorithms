/**
 * @param {string} sentence
 * @return {boolean}
 */
var checkIfPangram = function(sentence) {
    return new Set(sentence).size === 26;
};

const checkIfPangram = function(sentence) {
    sentence = sentence.toLowerCase();
    const alphabet = 'a,b,c,d,e,f,g,h,i,j,k,l,m,n,o,p,q,r,s,t,u,v,w,x,y,z'.split(',');
    const map = {};

    for (let i = 0; i < alphabet.length; i++) {
        map[alphabet[i]] = 0
    }

    for (let c of sentence) {
        map[c]++;
    }

    for (let c in map) {
        if (map[c] === 0) {
            return false;
        }
    }

    return true;
};