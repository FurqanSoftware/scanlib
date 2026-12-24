#include <math.h>
#include <stdio.h>

int main() {
	double x;
	int k;
	scanf("%lf %d", &x, &k);
	double y = 0, z = 0;
	y = pow(x, k);
	z = pow(x + 1, 0.5) / 2;
	
	return 0;
}
