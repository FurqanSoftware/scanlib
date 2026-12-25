const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let cmd = "";
while (token < tokens.length) {
	cmd = tokens[token++];
	let param = 0;
	if (cmd === "PUSH" || cmd === "REPEAT") {
		param = Number(tokens[token++]);
	}
}
