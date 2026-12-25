const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let N = Number(lines[line++]);
let A = new Array(N).fill(0);
for (let i = 0; i < N; i++) {
	A[i] = Number(lines[line++]);
}
