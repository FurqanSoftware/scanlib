let [X, Y, Z] = readline().trim().split(/\s+/).map(Number);
let C = Array.from({ length: X }, () => Array.from({ length: Y }, () => new Array(Z).fill(0n)));
for (let i = 0; i < X; i++) {
	for (let j = 0; j < Y; j++) {
		C[i][j] = readline().trim().split(/\s+/).map(BigInt);
	}
}
