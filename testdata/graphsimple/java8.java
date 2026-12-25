import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int M = in.nextInt();
		int[] U = new int[M];
		int[] V = new int[M];
		for (int i = 0; i < M; ++i) {
			U[i] = in.nextInt();
			V[i] = in.nextInt();
		}
	}
}
