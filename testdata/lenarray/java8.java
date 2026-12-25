import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int[] A = new int[N];
		for (int i = 0; i < N; ++i) {
			A[i] = in.nextInt();
		}
		String[] W = new String[N];
		for (int i = 0; i < N; ++i) {
			W[i] = in.next();
		}
	}
}
