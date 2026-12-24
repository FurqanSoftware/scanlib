#include <stdio.h>
#include <stdlib.h>

int main() {
	int T;
	scanf("%d", &T);
	for (int i = 0; i < T; ++i) {
		int n, q;
		scanf("%d %d", &n, &q);
		int *A = calloc(n, sizeof *A);
		for (int j = 0; j < n; ++j) {
			scanf("%d", &A[j]);
		}
		for (int j = 0; j < q; ++j) {
			int c, x = 0, y = 0, idx = 0;
			scanf("%d", &c);
			if (c == 1) {
				scanf("%d %d", &x, &y);
			} else if (c == 2) {
				scanf("%d", &idx);
			}
		}
		free(A);
	}
	
	return 0;
}
