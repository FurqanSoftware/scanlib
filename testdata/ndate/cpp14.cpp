#include <iostream>
#include <limits>
#include <string>

using namespace std;

int main() {
	int N;
	cin >> N;
	cin.ignore(numeric_limits<streamsize>::max(), '\n');
	for (int i = 0; i < N; ++i) {
		string G;
		getline(cin, G);
	}
	int Q;
	cin >> Q;
	cin.ignore(numeric_limits<streamsize>::max(), '\n');
	for (int i = 0; i < Q; ++i) {
		string Ql;
		getline(cin, Ql);
		string Qr;
		getline(cin, Qr);
	}

	return 0;
}
