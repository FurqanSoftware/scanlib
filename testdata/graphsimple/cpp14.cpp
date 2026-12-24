#include <iostream>
#include <vector>

using namespace std;

int main() {
	int N, M;
	cin >> N >> M;
	vector<int> U(M);
	vector<int> V(M);
	for (int i = 0; i < M; ++i) {
		cin >> U[i] >> V[i];
	}

	return 0;
}
