#include <iostream>
#include <string>
#include <vector>

using namespace std;

int main() {
	int T;
	cin >> T;
	for (int i = 0; i < T; ++i) {
		int n;
		cin >> n;
		for (int j = 0; j < n; ++j) {
			string k;
			int m;
			cin >> k >> m;
			vector<string> d(m);
			for (int u = 0; u < m; ++u) {
				cin >> d[u];
			}
		}
		int q;
		cin >> q;
		for (int j = 0; j < q; ++j) {
			string k;
			cin >> k;
		}
	}

	return 0;
}
