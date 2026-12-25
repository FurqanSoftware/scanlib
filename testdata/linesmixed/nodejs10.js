const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let N = Number(lines[line++]);
let title = lines[line++];
let L = new Array(N).fill("");
for (let i = 0; i < N; i++) {
	let k = Number(lines[line++]);
	L[i] = lines[line++];
}
