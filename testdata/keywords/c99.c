#include <stdio.h>
#include <stdlib.h>

int main() {
	int long_, class, func;
	scanf("%d %d %d", &long_, &class, &func);
	int *main_ = calloc(long_, sizeof *main_);
	for (int lambda = 0; lambda < long_; ++lambda) {
		scanf("%d", &main_[lambda]);
		class = class + main_[lambda];
	}
	
	free(main_);
	return 0;
}
