import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int s = 0;
		for (int i = 0; i < N; ++i) {
			int A = in.nextInt();
			s = s + A;
		}
	}
}
