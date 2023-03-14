/**
 * @param {number[]} groupSizes
 * @return {number[][]}
 */
const groupThePeople = function(groupSizes) {
    const groupMap = new Map();
    const res = [];

    for (let i = 0; i < groupSizes.length; i++) {
        const group = groupSizes[i];

        if (!groupMap.has(group)) {
            groupMap.set(group, [i])
        } else {
            if (groupMap.get(group).length === group) {
                res.push(groupMap.get(group));
                groupMap.set(group, [i])
            } else {
                groupMap.get(group).push(i);
            }
        }
    }

    for (let arr of groupMap.values()) {
        if (arr.length >= 1) {
            res.push(arr);
        }
    }

    return res;
};


const groupThePeople2 = function(groupSizes) {
    let idx = [];
    let res = [];

    for(let i = 0; i < groupSizes.length; i++) {
        let g = groupSizes[i];
        if (idx[g]) {
            idx[g].push(i);
        } else {
            idx[g] = [i]
        }

        if (idx[g].length === g) {
            res.push(idx[g])
            idx[g] = undefined
        }
    }


    return res;
};
