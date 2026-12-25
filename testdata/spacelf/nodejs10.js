const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let R = Number(tokens[token++]);
let C = Number(tokens[token++]);
for (let i = 0; i < R; i++) {
	for (let j = 0; j < C; j++) {
		let X = tokens[token++];
	}
}
