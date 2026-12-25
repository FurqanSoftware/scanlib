const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let Q = Number(tokens[token++]);
let A = new Array(N).fill(0);
for (let i = 0; i < N; i++) {
	A[i] = Number(tokens[token++]);
}
for (let i = 0; i < Q; i++) {
	let P = 0, C = 0, L = 0, R = 0, K = 0;
	let q = Number(tokens[token++]);
	if (q === 1) {
		P = Number(tokens[token++]);
		C = Number(tokens[token++]);
	} else if (q === 2) {
		L = Number(tokens[token++]);
		R = Number(tokens[token++]);
		K = Number(tokens[token++]);
	}
}
