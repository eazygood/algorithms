function maxProfit(exchangeRates) {
    if (exchangeRates.length < 2) {
        return 0
    }

    let minRate = exchangeRates[0].rate;
    let maxProfit = 0


    for (let i = 1; i < exchangeRates.length; i++) {
        const currentRate = exchangeRates[i].rate;
        minRate = Math.min(minRate, currentRate);
        const potentialRate = currentRate - minRate;
        maxProfit = Math.max(maxProfit, potentialRate);
    }

    return maxProfit;
}

const exchangeRates = [
    { date: '2023-01-01', rate: 1.10 },
    { date: '2023-01-02', rate: 1.15 },
    { date: '2023-01-03', rate: 1.08 },
    { date: '2023-01-04', rate: 1.20 },
    { date: '2023-01-05', rate: 1.25 },
];

console.log(maxProfit(exchangeRates)); 