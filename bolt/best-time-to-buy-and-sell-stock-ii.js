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

//This equation corresponds to when you are not holding a stock. 
//You are not holding a stock today because perhaps you didn't have any stocks yesterday 
//which we could sell today or maybe you have stocks that you want to sell today, 
//so at the end of the day we will not be holding any stocks.
//d_ik0 = Math.max(d_ik0, d_ik1 + prices[i]);

// This equation corresponds to when you are holding a stock. 
// You are holding a stock today because perhaps you had stocks yesterday 
//or maybe you want to buy stocks today, so at the end of the day we will be holding stocks.
// d_ik1 = Math.max(d_ik1, d_ik0 - prices[i]);

// This explanation should be clear. If you buy, you need to subtract prices[i] 
// from the profit, and if you sell, you need to increase prices[i] to the profit.

// dp[-1][k][0] = 0 // Because the day starts with 0 and here i is -1
// dp[-1][k][1] = -Infinity // Because we can't hold any stocks before the first day
// dp[i][0][0] = 0 // Because k = 0. There won't be any transactions so the profit will be zero
// dp[i][0][1] = -Infinity // Because k = 0. We can't hold any stocks without starting a transaction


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