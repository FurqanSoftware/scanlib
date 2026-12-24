#include <stdio.h>
#include <stdlib.h>

int main() {
	int N, Q;
	scanf("%d %d", &N, &Q);
	int *A = calloc(N, sizeof *A);
	for (int i = 0; i < N; ++i) {
		scanf("%d", &A[i]);
	}
	for (int i = 0; i < Q; ++i) {
		int q, P = 0, C = 0, L = 0, R = 0, K = 0;
		scanf("%d", &q);
		if (q == 1) {
			scanf("%d %d", &P, &C);
		} else if (q == 2) {
			scanf("%d %d %d", &L, &R, &K);
		}
	}
	
	free(A);
	return 0;
}
