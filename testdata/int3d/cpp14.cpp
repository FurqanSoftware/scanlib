#include <iostream>
#include <vector>

using namespace std;

int main() {
	int X, Y, Z;
	cin >> X >> Y >> Z;
	vector<vector<vector<long long>>> C(X, vector<vector<long long>>(Y, vector<long long>(Z)));
	for (int i = 0; i < X; ++i) {
		for (int j = 0; j < Y; ++j) {
			for (int k = 0; k < Z; ++k) {
				cin >> C[i][j][k];
			}
		}
	}

	return 0;
}
