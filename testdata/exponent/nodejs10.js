const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [A, B] = lines[line++].trim().split(/\s+/).map(Number);
let s = 0;
s = Math.pow(A, B);
