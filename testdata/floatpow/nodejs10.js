const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let [x, k] = lines[line++].trim().split(/\s+/).map(Number);
let y = 0, z = 0;
y = Math.pow(x, k);
z = Math.pow(x + 1, 0.5) / 2;
