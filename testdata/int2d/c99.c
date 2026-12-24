#include <stdio.h>
#include <stdlib.h>

int main() {
	int N, M;
	scanf("%d %d", &N, &M);
	int (*G)[M] = calloc(N, sizeof *G);
	for (int i = 0; i < N; ++i) {
		for (int j = 0; j < M; ++j) {
			scanf("%d", &G[i][j]);
		}
	}
	
	free(G);
	return 0;
}
