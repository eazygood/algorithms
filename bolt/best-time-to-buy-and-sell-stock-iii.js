/**
 * @param {number[]} prices
 * @return {number}
 */
var maxProfit = function(prices){
    let d_i20 = 0;
    let d_i21 = -Infinity; // base case for second transaction
    let d_i10 = 0;
    let d_i11 = -Infinity; //base case for second transaction
    
    for(let i=0; i<prices.length; i++){
      d_i10 = Math.max(d_i10, d_i11 + prices[i]);
      d_i11 = Math.max(d_i11,  0 - prices[i]);
      d_i20 = Math.max(d_i20, d_i21 + prices[i]);
      d_i21 = Math.max(d_i21, d_i10 - prices[i]);
     
    }
    return d_i20
  }

const maxProfit2 = function(prices) {
    const n = prices.length;

    if (n < 1) {
        return 0;
    }

    let buy1 = -Infinity;
    let buy2 = -Infinity;

    let profit = 0;
    let totalProfit = 0;

    for (let price of prices) {
        buy1 = Math.max(buy1, -price);
        profit = Math.max(profit, price + buy1);
        buy2 = Math.max(buy2, profit - price);
        totalProfit = Math.max(totalProfit, price + buy2);
    }

    return totalProfit;
};
