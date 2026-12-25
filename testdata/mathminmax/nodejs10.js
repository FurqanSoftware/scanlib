const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [A, B] = lines[line++].trim().split(/\s+/).map(Number);
let lo = 0;
let hi = 0;
lo = Math.min(A, B);
hi = Math.max(A, B);
