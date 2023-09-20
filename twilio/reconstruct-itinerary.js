/**
 * @param {string[][]} tickets
 * @return {string[]}
 */
const findItinerary = function(tickets) {
    const graph = {};
    
    for (const [src, dst] of tickets) {
        if (!graph[src]) graph[src] = [];
        graph[src].push(dst);
    }
    
    for (const key in graph) {
        graph[key].sort((a, b) => b.localeCompare(a));
    }
    
    const stack = ['JFK'];
    const itinerary = [];
    
    while (stack.length > 0) {
        while (graph[stack[stack.length - 1]] && graph[stack[stack.length - 1]].length > 0) {
            stack.push(graph[stack[stack.length - 1]].pop());
        }
        itinerary.push(stack.pop());
    }
    
    return itinerary.reverse();
};