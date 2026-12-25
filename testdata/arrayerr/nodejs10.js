const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let n = Number(tokens[token++]);
let i = Number(tokens[token++]);
let A = new Array(n).fill(0);
A[i] = Number(tokens[token++]);
