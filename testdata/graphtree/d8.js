let N = Number(readline());
let U = new Array(N - 1).fill(0);
let V = new Array(N - 1).fill(0);
for (let i = 0; i < N - 1; i++) {
	[U[i], V[i]] = readline().trim().split(/\s+/).map(Number);
}
