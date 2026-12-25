import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int Q = in.nextInt();
		for (int i = 0; i < N - 1; ++i) {
			int U = in.nextInt();
			int V = in.nextInt();
		}
		for (int i = 0; i < Q; ++i) {
			String op = in.next();
			int A = 0, B = 0;
			if (op.equals("Add")) {
				A = in.nextInt();
				B = in.nextInt();
			} else if (op.equals("Remove")) {
				A = in.nextInt();
				B = in.nextInt();
			}
		}
	}
}
