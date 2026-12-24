#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>

int main() {
	int N;
	scanf("%d", &N);
	bool big = false, odd = false;
	long long M = 0;
	if (N > 1000) {
		big = true;
		int *A = calloc(N, sizeof *A);
		for (int i = 0; i < N; ++i) {
			scanf("%d", &A[i]);
		}
		free(A);
	} else if (N == 0 || N == 1) {
		big = false;
	} else {
		scanf("%lld", &M);
		odd = (M - 5000000000LL) / 2 * 2 != M - 5000000000LL;
	}
	
	return 0;
}
