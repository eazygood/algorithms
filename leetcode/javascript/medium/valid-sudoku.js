const isValidSudoku = function(board) {
    const seen = new Set();

    for (let i = 0; i < 9; i++) {
        for (let j = 0; j < 9; j++) {
            const current = board[i][j];
            if (current !== '.') {
                const key1 = `${current} found in row ${i}`
                const key2 = `${current} found in column ${j}`
                const key3 = `${current} found in sub box ${Math.floor(i/3)} - ${Math.floor(j/3)}`

                if (seen.has(key1) || seen.has(key2) || seen.has(key3)) {
                    return false
                }

                seen.add(key1);
                seen.add(key2);
                seen.add(key3);
            }
        }
    }


    // console.log(seen);


    return true;
};