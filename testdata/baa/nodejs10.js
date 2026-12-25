const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let N = Number(lines[line++]);
let S = new Array(N).fill("");
for (let i = 0; i < N; i++) {
	S[i] = lines[line++].trim();
}
