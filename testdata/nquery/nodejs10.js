const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
for (let i = 0; i < N; i++) {
	let l = 0, h = 0;
	let w = "";
	let q = Number(tokens[token++]);
	if (q === 1) {
		w = tokens[token++];
	} else if (q === 2) {
		l = Number(tokens[token++]);
		h = Number(tokens[token++]);
	}
}
