#include <stdio.h>
#include <stdlib.h>

int main() {
	int n;
	scanf("%d", &n);
	int *A = calloc(n, sizeof *A);
	for (int i = 0; i < n; ++i) {
		scanf("%d", &A[i]);
	}
	
	free(A);
	return 0;
}
