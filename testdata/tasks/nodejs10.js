const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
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
