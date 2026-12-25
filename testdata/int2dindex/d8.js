let [N, M] = readline().trim().split(/\s+/).map(Number);
let G = Array.from({ length: N }, () => new Array(M).fill(0));
let [r, c] = readline().trim().split(/\s+/).map(Number);
