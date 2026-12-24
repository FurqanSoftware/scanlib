#include <stdio.h>
#include <stdlib.h>

int main() {
	int N, M;
	scanf("%d %d", &N, &M);
	int (*G)[M] = calloc(N, sizeof *G);
	int r, c;
	scanf("%d %d", &r, &c);
	
	free(G);
	return 0;
}
