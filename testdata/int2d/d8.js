let [N, M] = readline().trim().split(/\s+/).map(Number);
let G = Array.from({ length: N }, () => new Array(M).fill(0));
for (let i = 0; i < N; i++) {
	G[i] = readline().trim().split(/\s+/).map(Number);
}
