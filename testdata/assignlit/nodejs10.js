const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let s = 0;
let t = 0n;
let f = 0;
s = 0;
t = 0n;
f = 0;
for (let i = 0; i < N; i++) {
	let A = Number(tokens[token++]);
	s = s + A;
	t = t + BigInt(A);
	f = A;
}
let X = tokens[token++];
