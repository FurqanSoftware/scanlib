#include <stdio.h>
#include <stdlib.h>

int main() {
	int N;
	scanf("%d", &N);
	int *A = calloc(N, sizeof *A);
	
	free(A);
	return 0;
}
