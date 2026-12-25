const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let big = false, odd = false;
let M = 0n;
if (N > 1000) {
	big = true;
	let A = new Array(N).fill(0);
	for (let i = 0; i < N; i++) {
		A[i] = Number(tokens[token++]);
	}
} else if (N === 0 || N === 1) {
	big = false;
} else {
	M = BigInt(tokens[token++]);
	odd = (M - 5000000000n) / 2n * 2n !== M - 5000000000n;
}
