import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		for (int i = 0; i < N; ++i) {
			int l = 0, h = 0;
			String w = "";
			int q = in.nextInt();
			if (q == 1) {
				w = in.next();
			} else if (q == 2) {
				l = in.nextInt();
				h = in.nextInt();
			}
		}
	}
}
