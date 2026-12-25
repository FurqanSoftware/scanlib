let [N, M] = readline().trim().split(/\s+/).map(Number);
let U = new Array(M).fill(0);
let V = new Array(M).fill(0);
for (let i = 0; i < M; i++) {
	[U[i], V[i]] = readline().trim().split(/\s+/).map(Number);
}
