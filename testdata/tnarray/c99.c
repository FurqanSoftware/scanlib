#include <stdio.h>
#include <stdlib.h>

int main() {
	int t;
	scanf("%d", &t);
	for (int i = 0; i < t; ++i) {
		int n;
		scanf("%d", &n);
		int *a = calloc(n, sizeof *a);
		for (int j = 0; j < n; ++j) {
			scanf("%d", &a[j]);
		}
		free(a);
	}
	
	return 0;
}
