const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let A = new Array(3).fill(0);
[A[0], A[1], A[2]] = lines[line++].trim().split(/\s+/).map(Number);
