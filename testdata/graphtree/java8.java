import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int[] U = new int[N - 1];
		int[] V = new int[N - 1];
		for (int i = 0; i < N - 1; ++i) {
			U[i] = in.nextInt();
			V[i] = in.nextInt();
		}
	}
}
