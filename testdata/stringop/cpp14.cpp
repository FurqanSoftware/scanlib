#include <iostream>
#include <string>

using namespace std;

int main() {
	int N, Q;
	cin >> N >> Q;
	for (int i = 0; i < N - 1; ++i) {
		int U, V;
		cin >> U >> V;
	}
	for (int i = 0; i < Q; ++i) {
		string op;
		cin >> op;
		int A = 0, B = 0;
		if (op == "Add") {
			cin >> A >> B;
		} else if (op == "Remove") {
			cin >> A >> B;
		}
	}

	return 0;
}
