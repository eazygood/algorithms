/**
 * @param {number[]} prices
 * @return {number}
 */
 const maxProfit = function(prices) {
    const n = prices.length
    if (n < 1) {
        return 0
    }
    
    let buy1 = -prices[0];
    let buy2 = -prices[0];
    let profit1 = 0;
    let totalProfit = 0;
    
    for (let i = 0; i < prices.length; i++) {
        const price = prices[i]
        buy1 = Math.max(buy1, -price);
        profit1 = Math.max(profit1, price + buy1);
        buy2 = Math.max(buy2, profit1 - price)
        totalProfit = Math.max(totalProfit, price + buy2)
    }
    
    
    return totalProfit;
};
