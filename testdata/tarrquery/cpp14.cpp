#include <iostream>
#include <vector>

using namespace std;

int main() {
	int T;
	cin >> T;
	for (int i = 0; i < T; ++i) {
		int n, q;
		cin >> n >> q;
		vector<int> A(n);
		for (int j = 0; j < n; ++j) {
			cin >> A[j];
		}
		for (int j = 0; j < q; ++j) {
			int c, x = 0, y = 0, idx = 0;
			cin >> c;
			if (c == 1) {
				cin >> x >> y;
			} else if (c == 2) {
				cin >> idx;
			}
		}
	}

	return 0;
}
