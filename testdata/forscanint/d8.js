const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let a = 0, b = 0;
let n = 0;
while (token < tokens.length) {
	a = Number(tokens[token++]);
	b = Number(tokens[token++]);
	n = n + 1;
}
