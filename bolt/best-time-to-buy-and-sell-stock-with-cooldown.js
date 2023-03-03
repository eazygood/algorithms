/**
 * @param {number[]} prices
 * @return {number}
 */
const maxProfit = function(prices) {
    let d_ik0 = 0;
    let d_ik1 = -Infinity
    let d_ik0_pre = 0;

    for (let price of prices) {
        let d_ik0_old = d_ik0;

        d_ik0 = Math.max(d_ik0, d_ik1 + price);
        d_ik1 = Math.max(d_ik1, d_ik0_pre - price);
        d_ik0_pre = d_ik0_old;
    }

    return d_ik0;
};