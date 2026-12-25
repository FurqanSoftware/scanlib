const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let t = Number(lines[line++]);
for (let i = 0; i < t; i++) {
	let n = Number(lines[line++]);
	let a = lines[line++].trim().split(/\s+/).map(Number);
}
