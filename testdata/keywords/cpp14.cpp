#include <iostream>
#include <vector>

using namespace std;

int main() {
	int long_, class_, func;
	cin >> long_ >> class_ >> func;
	vector<int> main_(long_);
	for (int lambda = 0; lambda < long_; ++lambda) {
		cin >> main_[lambda];
		class_ = class_ + main_[lambda];
	}

	return 0;
}
