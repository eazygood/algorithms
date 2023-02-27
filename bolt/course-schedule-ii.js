/**
 * @param {number} numCourses
 * @param {number[][]} prerequisites
 * @return {number[]}
 */
const findOrder = function(numCourses, prerequisites) {
    const adjacencyList = new Map();
    const inDegree = new Array(numCourses).fill(0);

    // Create the adjacency list and calculate indegrees for all nodes
    for (let i = 0; i < prerequisites.length; i++) {
        let [course, prereq] = prerequisites[i];

        if (adjacencyList.has(prereq)) {
            adjacencyList.get(prereq).push(course);
        } else {
            adjacencyList.set(prereq, [course])
        }

        inDegree[course]++;
    }

    // create a queue with all nodes that have indegree of 0
    const queue = [];
    for (let i = 0; i < numCourses; i++) {
        if (inDegree[i] === 0) {
            queue.push(i);
        }
    }

    console.log(inDegree);

    const result = [];

    // traverse the graph using BFS and updates indegree
    while(queue.length > 0) {
        let node = queue.shift();
        result.push(node);

        if (adjacencyList.has(node)) {
            let neighbors = adjacencyList.get(node);

            for (let i = 0; i < neighbors.length; i++) {
                inDegree[neighbors[i]]--;
                if (inDegree[neighbors[i]] === 0) {
                    queue.push(neighbors[i])
                }
            }
        }
    }


    return result.length === numCourses ? result : [];
};