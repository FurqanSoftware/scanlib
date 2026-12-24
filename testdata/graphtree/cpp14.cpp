#include <iostream>
#include <vector>

using namespace std;

int main() {
	int N;
	cin >> N;
	vector<int> U(N - 1);
	vector<int> V(N - 1);
	for (int i = 0; i < N - 1; ++i) {
		cin >> U[i] >> V[i];
	}

	return 0;
}
