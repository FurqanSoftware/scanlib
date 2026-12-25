const tokens = require("fs").readFileSync(0, "utf8").match(/\S+/g) || [];
let token = 0;

let long = Number(tokens[token++]);
let class_ = Number(tokens[token++]);
let func = Number(tokens[token++]);
let main = new Array(long).fill(0);
for (let lambda = 0; lambda < long; lambda++) {
	main[lambda] = Number(tokens[token++]);
	class_ = class_ + main[lambda];
}
