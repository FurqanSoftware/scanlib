#include <iostream>

using namespace std;

int main() {
	int N;
	cin >> N;
	int s = 0;
	for (int i = 0; i < N; ++i) {
		int A;
		cin >> A;
		s = s + A;
	}

	return 0;
}
