const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let A = new Array(N).fill(0);
let s = 0;
for (let i = 0; i < N; i++) {
	A[i] = Number(tokens[token++]);
	s = s + A[i];
}
