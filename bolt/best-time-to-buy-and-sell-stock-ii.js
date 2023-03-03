/**
 * @param {number[]} prices
 * @return {number}
 * O(n) - time
 * O(1) - space
 */
const maxProfit = function(prices) {
    // i - day , k- transaction, 0 - not holding stock / 1 - holding stock
 let d_ik0 = 0;
 let d_ik1 = -Infinity;
 
 for(let i=0; i<prices.length;i++){
   d_ik0 = Math.max(d_ik0, d_ik1 + prices[i]);
   d_ik1 = Math.max(d_ik1, d_ik0 - prices[i]);
 }
 return d_ik0;
};

const maxProfit2 = function(prices) {
    if (prices.length < 1) {
        return 0;
    }

    let profit = 0;

    for (let i = 1; i < prices.length; i++) {
        let prev = prices[i - 1];
        let current = prices[i];

        if (prev < current) {
            profit += current - prev;
        }

    }


    return profit;
};