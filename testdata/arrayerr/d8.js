const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let n = Number(tokens[token++]);
let i = Number(tokens[token++]);
let A = new Array(n).fill(0);
A[i] = Number(tokens[token++]);
