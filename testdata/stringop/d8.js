const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let Q = Number(tokens[token++]);
for (let i = 0; i < N - 1; i++) {
	let U = Number(tokens[token++]);
	let V = Number(tokens[token++]);
}
for (let i = 0; i < Q; i++) {
	let op = tokens[token++];
	let A = 0, B = 0;
	if (op === "Add") {
		A = Number(tokens[token++]);
		B = Number(tokens[token++]);
	} else if (op === "Remove") {
		A = Number(tokens[token++]);
		B = Number(tokens[token++]);
	}
}
