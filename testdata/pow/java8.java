import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int Q = in.nextInt();
		int[] A = new int[N];
		for (int i = 0; i < N; ++i) {
			A[i] = in.nextInt();
		}
		for (int i = 0; i < Q; ++i) {
			int P = 0, C = 0, L = 0, R = 0, K = 0;
			int q = in.nextInt();
			if (q == 1) {
				P = in.nextInt();
				C = in.nextInt();
			} else if (q == 2) {
				L = in.nextInt();
				R = in.nextInt();
				K = in.nextInt();
			}
		}
	}
}
