import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		boolean big = false, odd = false;
		long M = 0;
		if (N > 1000) {
			big = true;
			int[] A = new int[N];
			for (int i = 0; i < N; ++i) {
				A[i] = in.nextInt();
			}
		} else if (N == 0 || N == 1) {
			big = false;
		} else {
			M = in.nextLong();
			odd = (M - 5000000000L) / 2 * 2 != M - 5000000000L;
		}
	}
}
