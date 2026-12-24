#include <stdio.h>

int main() {
	int T;
	scanf("%d", &T);
	for (int i = 0; i < T; ++i) {
		int n, q;
		scanf("%d %d", &n, &q);
		int A[n];
		for (int j = 0; j < n; ++j) {
			scanf("%d", &A[j]);
		}
		for (int j = 0; j < q; ++j) {
			int c, x, y, idx;
			scanf("%d", &c);
			if (c==1) {
				scanf("%d %d", &x, &y);
			} else if (c==2) {
				scanf("%d", &idx);
			}
		}
	}
	
	return 0;
}
