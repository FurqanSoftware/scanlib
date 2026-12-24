#include <stdio.h>
#include <stdlib.h>

int main() {
	int *A = calloc(3, sizeof *A);
	scanf("%d %d %d", &A[0], &A[1], &A[2]);
	
	free(A);
	return 0;
}
