const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [A, B, C, D] = lines[line++].trim().split(/\s+/).map(Number);
let [Af, Bf, Cf, Df] = lines[line++].trim().split(/\s+/).map(Number);
let T = "";
if (A * B === 0) {
	T = lines[line++].trim();
}
