#include <algorithm>
#include <cmath>
#include <cstdlib>
#include <iostream>
#include <string>
#include <vector>

using namespace std;

int main() {
	int N;
	long long M;
	string S;
	cin >> N >> M >> S;
	long long lo = 0, hi = 0;
	lo = min<long long>(N, M);
	hi = max<long long>(M, 10);
	int d = 0;
	d = abs(N - (int)S.size());
	vector<int> A(max(N, (int)S.size()));
	for (int i = 0; i < min(N, (int)S.size()); ++i) {
		cin >> A[i];
	}

	return 0;
}
