const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let cmd = "";
while (token < tokens.length) {
	cmd = tokens[token++];
	let param = 0;
	if (cmd === "PUSH" || cmd === "REPEAT") {
		param = Number(tokens[token++]);
	}
}
