#include <stdio.h>

int main() {
	int N;
	scanf("%d", &N);
	int U[N-1];
	int V[N-1];
	for (int i = 0; i < N-1; ++i) {
		scanf("%d %d", &U[i], &V[i]);
	}
	
	return 0;
}
