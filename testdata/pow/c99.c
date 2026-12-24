#include <stdio.h>

int main() {
	int N, Q;
	scanf("%d %d", &N, &Q);
	int A[N];
	for (int i = 0; i < N; ++i) {
		scanf("%d", &A[i]);
	}
	for (int i = 0; i < Q; ++i) {
		int q, P, C, L, R, K;
		scanf("%d", &q);
		if (q==1) {
			scanf("%d %d", &P, &C);
		} else if (q==2) {
			scanf("%d %d %d", &L, &R, &K);
		}
	}
	
	return 0;
}
