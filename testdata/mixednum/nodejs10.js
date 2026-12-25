const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [N, M, F] = lines[line++].trim().split(/\s+/);
N = Number(N);
M = BigInt(M);
F = Number(F);
