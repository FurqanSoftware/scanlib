import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int[] A = new int[N];
		int s = 0;
		for (int i = 0; i < N; ++i) {
			A[i] = in.nextInt();
			s = s + A[i];
		}
	}
}
