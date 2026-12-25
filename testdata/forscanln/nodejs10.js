const lines = require("fs").readFileSync(0, "utf8").replace(/\n$/, "").split("\n");
let line = 0;

let S = "";
while (line < lines.length) {
	S = lines[line++];
}
