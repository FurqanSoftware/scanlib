#include <stdio.h>
#include <stdlib.h>

int main() {
	int N;
	scanf("%d", &N);
	int *A = calloc(N, sizeof *A);
	for (int i = 0; i < N; ++i) {
		scanf("%d", &A[i]);
	}
	
	free(A);
	return 0;
}
