#include <iostream>
#include <vector>

using namespace std;

int main() {
	int N;
	cin >> N;
	bool big = false, odd = false;
	long long M = 0;
	if (N > 1000) {
		big = true;
		vector<int> A(N);
		for (int i = 0; i < N; ++i) {
			cin >> A[i];
		}
	} else if (N == 0 || N == 1) {
		big = false;
	} else {
		cin >> M;
		odd = (M - 5000000000LL) / 2 * 2 != M - 5000000000LL;
	}

	return 0;
}
