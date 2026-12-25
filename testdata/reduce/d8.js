const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let s = 0;
for (let i = 0; i < N; i++) {
	let A = Number(tokens[token++]);
	s = s + A;
}
