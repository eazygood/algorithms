/**
 * @param {string[]} strs
 * @return {string[][]}
 */
var groupAnagrams = function(strs) {
    const map = new Map()

    for(let str of strs){
        const sortedStr = str.split('').sort().join('')

        const foundKey = map.get(sortedStr)
        
        if(foundKey){
            foundKey.push(str)
            map.set(sortedStr, foundKey)
            continue
        }

        map.set(sortedStr, [str])
    }

    return Array.from(map.values())
};