const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let N = Number(lines[line++]);
let U = new Array(N - 1).fill(0);
let V = new Array(N - 1).fill(0);
for (let i = 0; i < N - 1; i++) {
	[U[i], V[i]] = lines[line++].trim().split(/\s+/).map(Number);
}
