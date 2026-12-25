let [R, C] = readline().trim().split(/\s+/).map(Number);
let G = new Array(R).fill("");
for (let i = 0; i < R; i++) {
	G[i] = readline().trim();
}
