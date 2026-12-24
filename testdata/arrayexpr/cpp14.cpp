#include <iostream>
#include <vector>

using namespace std;

int main() {
	int N;
	cin >> N;
	vector<int> A(N);
	int s = 0;
	for (int i = 0; i < N; ++i) {
		cin >> A[i];
		s = s + A[i];
	}

	return 0;
}
