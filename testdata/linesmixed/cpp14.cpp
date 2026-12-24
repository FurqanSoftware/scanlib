#include <iostream>
#include <limits>
#include <string>
#include <vector>

using namespace std;

int main() {
	int N;
	cin >> N;
	cin.ignore(numeric_limits<streamsize>::max(), '\n');
	string title;
	getline(cin, title);
	vector<string> L(N);
	for (int i = 0; i < N; ++i) {
		int k;
		cin >> k;
		cin.ignore(numeric_limits<streamsize>::max(), '\n');
		getline(cin, L[i]);
	}

	return 0;
}
