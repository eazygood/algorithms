/**
 * @param {string[][]} equations
 * @param {number[]} values
 * @param {string[][]} queries
 * @return {number[]}
 */
var calcEquation = function(equations, values, queries) {
    const graph = {};

    for (let i = 0; i < equations.length; i++) {
        const a = equations[i][0];
        const b = equations[i][1];
        const v = values[i];

        if (!graph[a]) {
            graph[a] = {}
        }

        if (!graph[b]) {
            graph[b] = {}
        }

        graph[a][b] = v;
        graph[b][a] = 1 / v;
    }

    const answers = [];

    for (let query of queries) {
        const p = query[0];
        const q = query[1];

        const visited = new Set();

        answers.push(dfs(p, q, graph, visited))
    }

    return answers;
};

function dfs(start, end, graph, visited) {
    if (!graph[start] || !graph[end]) {
        return -1.0
    }

    if (start === end) {
        return 1.0
    }

    visited.add(start)
    let neighbors = graph[start];

    for (let neighbor in neighbors) {
        console.log(neighbor, end)
        if (!visited.has(neighbor)) {
            let result  = dfs(neighbor, end, graph, visited)

            if (result !== -1.0) {
                return neighbors[neighbor] * result
            }
        }
    }

    return -1.0
}