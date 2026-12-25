const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let s = 0;
for (let i = 0; i < N; i++) {
	let A = Number(tokens[token++]);
	s = s + A;
}
