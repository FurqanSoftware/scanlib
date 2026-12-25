const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let N = Number(lines[line++]);
let A = lines[line++].trim().split(/\s+/).map(Number);
let W = lines[line++].trim().split(/\s+/);
