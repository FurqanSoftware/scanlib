import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		long M = in.nextLong();
		String S = in.next();
		long lo = 0, hi = 0;
		lo = Math.min(N, M);
		hi = Math.max(M, 10);
		int d = 0;
		d = Math.abs(N - S.length());
		int[] A = new int[Math.max(N, S.length())];
		for (int i = 0; i < Math.min(N, S.length()); ++i) {
			A[i] = in.nextInt();
		}
	}
}
