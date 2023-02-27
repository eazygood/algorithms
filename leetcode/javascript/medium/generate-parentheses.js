/**
 * @param {number} n
 * @return {string[]}
 */
const generateParenthesis = function(n) {
    const stack = [];
    const res = [];

    const backtrack = (openN, closeN) => {
        if (openN === n && closeN === n) {
            res.push(stack.join(''));
            return
        }

        if (openN < n) {
            stack.push("(")
            backtrack(openN+1, closeN);
            stack.pop();
        }

        if (closeN < openN) {
            stack.push(")")
            backtrack(openN, closeN+1);
            stack.pop();
        }
    }

    backtrack(0, 0);


    return res;
};

const generateParenthesis2 = function(n) {
    const res = [];
    const generate = (n, open, close, s, res) => {
        if (open === n && close === n) {
            res.push(s)
            return;
        }

        if (open < n) {
            generate(n, open+1, close, s + "(", res);
        }

        if (close < open) {
            generate(n, open, close+1, s + ")", res);
        }
    }

    generate(n, 0, 0, "", res);

    return res;
};