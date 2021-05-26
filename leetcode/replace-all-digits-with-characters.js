/**
 * @param {string} s
 * @return {string}
 */
 const replaceDigits = function(s) {
    const chars = s.split('');
    let shifted = ''
    for (let i = 0, j= 1; i < chars.length; i += 2, j += 2) {
        let ch = chars[i];
        let idx = j < chars.length ? chars[j] : null;
        
        shifted += ch;

        if (!idx) {
            continue;
        }
		
		let nextCharCode = ch.charCodeAt(0) + parseInt(idx)

		shifted += String.fromCharCode(nextCharCode);
        
    }
    
    console.log(shifted);
    
    return shifted;
};



let str = "a1b2c3d4e";

replaceDigits(str);