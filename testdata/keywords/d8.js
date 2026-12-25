const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let long = Number(tokens[token++]);
let class_ = Number(tokens[token++]);
let func = Number(tokens[token++]);
let main = new Array(long).fill(0);
for (let lambda = 0; lambda < long; lambda++) {
	main[lambda] = Number(tokens[token++]);
	class_ = class_ + main[lambda];
}
