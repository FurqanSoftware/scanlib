#include <stdio.h>
#include <stdlib.h>

int main() {
	int N;
	scanf("%d", &N);
	int *U = calloc(N - 1, sizeof *U);
	int *V = calloc(N - 1, sizeof *V);
	for (int i = 0; i < N - 1; ++i) {
		scanf("%d %d", &U[i], &V[i]);
	}
	
	free(V);
	free(U);
	return 0;
}
