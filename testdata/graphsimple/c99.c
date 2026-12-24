#include <stdio.h>
#include <stdlib.h>

int main() {
	int N, M;
	scanf("%d %d", &N, &M);
	int *U = calloc(M, sizeof *U);
	int *V = calloc(M, sizeof *V);
	for (int i = 0; i < M; ++i) {
		scanf("%d %d", &U[i], &V[i]);
	}
	
	free(V);
	free(U);
	return 0;
}
