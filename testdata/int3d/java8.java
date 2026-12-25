import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int X = in.nextInt();
		int Y = in.nextInt();
		int Z = in.nextInt();
		long[][][] C = new long[X][Y][Z];
		for (int i = 0; i < X; ++i) {
			for (int j = 0; j < Y; ++j) {
				for (int k = 0; k < Z; ++k) {
					C[i][j][k] = in.nextLong();
				}
			}
		}
	}
}
