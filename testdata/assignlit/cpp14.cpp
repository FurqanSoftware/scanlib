#include <iostream>
#include <string>

using namespace std;

int main() {
	int N;
	cin >> N;
	int s = 0;
	long long t = 0;
	double f = 0;
	s = 0;
	t = 0;
	f = 0;
	for (int i = 0; i < N; ++i) {
		int A;
		cin >> A;
		s = s + A;
		t = t + A;
		f = A;
	}
	string X;
	cin >> X;

	return 0;
}
