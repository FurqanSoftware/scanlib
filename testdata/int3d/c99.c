#include <stdio.h>
#include <stdlib.h>

int main() {
	int X, Y, Z;
	scanf("%d %d %d", &X, &Y, &Z);
	long long (*C)[Y][Z] = calloc(X, sizeof *C);
	for (int i = 0; i < X; ++i) {
		for (int j = 0; j < Y; ++j) {
			for (int k = 0; k < Z; ++k) {
				scanf("%lld", &C[i][j][k]);
			}
		}
	}
	
	free(C);
	return 0;
}
