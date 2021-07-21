/**
 * @param {string} s
 * @param {string} t
 * @return {boolean}
 */
 const isIsomorphic2 = function(s, t) {
    if (s.length !== t.length) {
        return false;
    }
    
    const map = new Map();
    const reserved = new Map();
    
    for (let i = 0; i < s.length; i++) {
        if (map.has(s[i])) {
            let ch = map.get(s[i])
            
            
            if (ch !== t[i]) {
                return false;
            }
            
        } else {
            
            if (reserved.has(t[i])) {
                return false;
            } else {
                reserved.set(t[i], true)
            }
            
            map.set(s[i], t[i])
        } 
    }
    
    return true;
};

const isIsomorphic = function(s, t) {
    const hash1 = {}
    const hash2 = {}
    
    for (let i = 0; i < s.length; i++) {
        if (hash1[s[i]] !== hash2[t[i]]) {
            return false;
        }
        
        hash1[s[i]] = i
        hash2[t[i]] = i
    }
    
    return true;
};