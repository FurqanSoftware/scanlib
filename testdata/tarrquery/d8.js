const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let T = Number(tokens[token++]);
for (let i = 0; i < T; i++) {
	let n = Number(tokens[token++]);
	let q = Number(tokens[token++]);
	let A = new Array(n).fill(0);
	for (let j = 0; j < n; j++) {
		A[j] = Number(tokens[token++]);
	}
	for (let j = 0; j < q; j++) {
		let x = 0, y = 0, idx = 0;
		let c = Number(tokens[token++]);
		if (c === 1) {
			x = Number(tokens[token++]);
			y = Number(tokens[token++]);
		} else if (c === 2) {
			idx = Number(tokens[token++]);
		}
	}
}
