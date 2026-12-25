const lines = [];
for (let line = readline(); line !== undefined; line = readline()) {
	lines.push(line);
}
const tokens = lines.join("\n").match(/\S+/g) || [];
let token = 0;

let N = Number(tokens[token++]);
let M = BigInt(tokens[token++]);
let S = tokens[token++];
let lo = 0n, hi = 0n;
lo = (BigInt(N) < M ? BigInt(N) : M);
hi = (M > 10n ? M : 10n);
let d = 0;
d = Math.abs(N - S.length);
let A = new Array(Math.max(N, S.length)).fill(0);
for (let i = 0; i < Math.min(N, S.length); i++) {
	A[i] = Number(tokens[token++]);
}
