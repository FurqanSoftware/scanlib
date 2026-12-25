import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int long_ = in.nextInt();
		int class_ = in.nextInt();
		int func = in.nextInt();
		int[] main_ = new int[long_];
		for (int lambda = 0; lambda < long_; ++lambda) {
			main_[lambda] = in.nextInt();
			class_ = class_ + main_[lambda];
		}
	}
}
