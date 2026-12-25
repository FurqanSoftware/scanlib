import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int T = in.nextInt();
		for (int i = 0; i < T; ++i) {
			int n = in.nextInt();
			int q = in.nextInt();
			int[] A = new int[n];
			for (int j = 0; j < n; ++j) {
				A[j] = in.nextInt();
			}
			for (int j = 0; j < q; ++j) {
				int x = 0, y = 0, idx = 0;
				int c = in.nextInt();
				if (c == 1) {
					x = in.nextInt();
					y = in.nextInt();
				} else if (c == 2) {
					idx = in.nextInt();
				}
			}
		}
	}
}
