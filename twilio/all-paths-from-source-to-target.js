/**
 * @param {number[][]} graph
 * @return {number[][]}
 */
var allPathsSourceTarget = function(graph) {
    let resArr = [];
    let currPath = [0];
    let connectors = graph[0];
    
    dfs(graph, currPath, connectors, resArr)
    
    return resArr;
};

function dfs(graph, currPath, connectors, resArr) {
    if (currPath[currPath.length - 1] === graph.length - 1) {
        resArr.push(currPath);
        return;
    }
    
    for (let i = 0; i < connectors.length; i++) {
        let arr = new Array(...currPath, connectors[i]);
        
        dfs(graph, arr, graph[connectors[i]], resArr);
    }
    
}

var allPathsSourceTarget2 = function(graph) {
    const res = [];
    const queue = [[0]];
    

    while (queue.length > 0) {
        let curPath = queue.shift();
        console.log('1', curPath);
        let curNode = curPath[curPath.length - 1];
        console.log('2', curNode)
        
        if (curNode === graph.length -1) {
            res.push(curPath)
            continue;
        }
        
        
        
        for (let i = 0; i < graph[curNode].length; i++) {
            let arr = new Array(...curPath, graph[curNode][i])
            console.log('ar', arr)
            queue.push(arr)
        }
        
        console.log('3', queue)
    }
    
    
    return res;
};