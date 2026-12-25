const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [A, B, G] = lines[line++].trim().split(/\s+/).map(Number);
let [P, Q] = lines[line++].trim().split(/\s+/).map(Number);
