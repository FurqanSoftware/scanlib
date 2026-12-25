const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let n = 0;
let cs = Number(lines[line++]);
for (let i = 1; i < cs + 1; i++) {
	n = Number(lines[line++]);
}
