
let accounts = [[1,2,3],[3,2,1]];

/**
 * @param {number[][]} accounts
 * @return {number}
 */
const maximumWealth = function(accounts) {
    return Math.max(...accounts.map((account) => account.reduce((a,b) => a + b)));
};

maximumWealth(accounts);