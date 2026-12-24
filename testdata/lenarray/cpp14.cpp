#include <iostream>
#include <string>
#include <vector>

using namespace std;

int main() {
	int N;
	cin >> N;
	vector<int> A(N);
	for (int i = 0; i < N; ++i) {
		cin >> A[i];
	}
	vector<string> W(N);
	for (int i = 0; i < N; ++i) {
		cin >> W[i];
	}

	return 0;
}
