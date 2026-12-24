#include <iostream>
#include <string>

using namespace std;

int main() {
	string cmd;
	while (cin >> cmd) {
		int param = 0;
		if (cmd == "PUSH" || cmd == "REPEAT") {
			cin >> param;
		}
		if (cmd == "REPEAT") {
		}
	}

	return 0;
}
