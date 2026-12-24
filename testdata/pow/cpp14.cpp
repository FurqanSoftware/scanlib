#include <iostream>
#include <vector>

using namespace std;

int main() {
	int N, Q;
	cin >> N >> Q;
	vector<int> A(N);
	for (int i = 0; i < N; ++i) {
		cin >> A[i];
	}
	for (int i = 0; i < Q; ++i) {
		int q, P = 0, C = 0, L = 0, R = 0, K = 0;
		cin >> q;
		if (q == 1) {
			cin >> P >> C;
		} else if (q == 2) {
			cin >> L >> R >> K;
		}
	}

	return 0;
}
