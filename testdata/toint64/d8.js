const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let R = Number(tokens[token++]);
let C = Number(tokens[token++]);
for (let i = 0; i < R; i++) {
	for (let j = 0; j < C; j++) {
		let X = tokens[token++];
	}
}
