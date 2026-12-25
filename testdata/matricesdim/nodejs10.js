const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [R, C] = lines[line++].trim().split(/\s+/).map(Number);
let G = new Array(R).fill("");
for (let i = 0; i < R; i++) {
	G[i] = lines[line++].trim();
}
