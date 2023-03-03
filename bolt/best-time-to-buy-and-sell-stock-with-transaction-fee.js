/**
 * @param {number[]} prices
 * @param {number} fee
 * @return {number}
 */
const maxProfit = function(prices, fee) {
    let d_ik0 = 0;
    let d_ik1 = -Infinity
    
    for (let price of prices) {
        d_ik0 = Math.max(d_ik0, d_ik1 + price);
        d_ik1 = Math.max(d_ik1, d_ik0 - price - fee)
    }

    return d_ik0;
};