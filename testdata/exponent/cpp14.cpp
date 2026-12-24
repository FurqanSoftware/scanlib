#include <iostream>

using namespace std;

long long ipow(long long base, long long exp) {
	long long result = 1;
	for (; exp > 0; exp >>= 1) {
		if (exp & 1) {
			result *= base;
		}
		base *= base;
	}
	return result;
}

int main() {
	int A, B;
	cin >> A >> B;
	int s = 0;
	s = ipow(A, B);

	return 0;
}
