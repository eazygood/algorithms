// array of currency conversion rates. E.g. ['USD', 'GBP', 0.77] which means 1 USD is equal to 0.77 GBP
// an array containing a 'from' currency and a 'to' currency
// Given the above parameters, find the conversion rate that maps to the 'from' currency to the 'to' currency.
// Your return value should be a number.

// Example:
// You are given the following parameters:

// Rates: ['USD', 'JPY', 110] ['US', 'AUD', 1.45] ['JPY', 'GBP', 0.0070]
// To/From currency ['GBP', 'AUD']
// Find the rate for the 'To/From' curency. In this case, the correct result is 1.89.

function convertCurrency(rates, from, to) {
    const graph = {}

    for (let [from, to, rate] of rates) {
        if (!(from in graph)) {
            graph[from] = [];
        }

        if (!(to in graph)) {
            graph[to] = [];
        }

        graph[from].push([to, rate]);
        graph[to].push([from, 1/rate]);
    }

    console.log(graph);

    const visited = new Set();
    let minRate = 1.0;

    const result = convertCurrencyHelper(graph, from, to, minRate, visited);
x
    console.log(result.toFixed(1))

    return result.toFixed(1);
}

function convertCurrencyHelper(graph, curr, target, minRate, visited) {
    if (curr === target) {
        return minRate;
    }

    visited.add(curr);
    const neighbors = graph[curr];

    for (const [neighbor, rate] of neighbors) {
        if (!visited.has(neighbor)) {
            const result = convertCurrencyHelper(graph, neighbor, target, minRate * rate, visited)

            if (result !== -1.0) {
                return result;
            }
        }
    }

    return -1.0
}

const rates = [['USD', 'JPY', 110], ['USD', 'AUD', 1.45], ['JPY', 'GBP', 0.0070]]
const from = 'USD'
const to = 'AUD'

convertCurrency(rates, from, to)