const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let T = Number(tokens[token++]);
for (let i = 0; i < T; i++) {
	let n = Number(tokens[token++]);
	for (let j = 0; j < n; j++) {
		let k = tokens[token++];
		let m = Number(tokens[token++]);
		let d = new Array(m).fill("");
		for (let u = 0; u < m; u++) {
			d[u] = tokens[token++];
		}
	}
	let q = Number(tokens[token++]);
	for (let j = 0; j < q; j++) {
		let k = tokens[token++];
	}
}
