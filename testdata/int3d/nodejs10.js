const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [X, Y, Z] = lines[line++].trim().split(/\s+/).map(Number);
let C = Array.from({ length: X }, () => Array.from({ length: Y }, () => new Array(Z).fill(0n)));
for (let i = 0; i < X; i++) {
	for (let j = 0; j < Y; j++) {
		C[i][j] = lines[line++].trim().split(/\s+/).map(BigInt);
	}
}
