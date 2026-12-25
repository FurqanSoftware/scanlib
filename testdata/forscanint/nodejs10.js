const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let a = 0, b = 0;
let n = 0;
while (token < tokens.length) {
	a = Number(tokens[token++]);
	b = Number(tokens[token++]);
	n = n + 1;
}
