#include <iostream>

using namespace std;

int main() {
	int N, Q;
	cin >> N >> Q;
	int A[N];
	for (int i = 0; i < N; ++i) {
		cin >> A[i];
	}
	for (int i = 0; i < Q; ++i) {
		int q, P, C, L, R, K;
		cin >> q;
		if (q==1) {
			cin >> P >> C;
		} else if (q==2) {
			cin >> L >> R >> K;
		}
	}
	
	return 0;
}
