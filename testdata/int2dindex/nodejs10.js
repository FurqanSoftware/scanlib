const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [N, M] = lines[line++].trim().split(/\s+/).map(Number);
let G = Array.from({ length: N }, () => new Array(M).fill(0));
let [r, c] = lines[line++].trim().split(/\s+/).map(Number);
