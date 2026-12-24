#include <stdio.h>
#include <stdlib.h>

int main() {
	int n, i;
	scanf("%d %d", &n, &i);
	int *A = calloc(n, sizeof *A);
	scanf("%d", &A[i]);
	
	free(A);
	return 0;
}
