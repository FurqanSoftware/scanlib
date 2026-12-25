import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		int s = 0;
		long t = 0;
		double f = 0;
		s = 0;
		t = 0;
		f = 0;
		for (int i = 0; i < N; ++i) {
			int A = in.nextInt();
			s = s + A;
			t = t + A;
			f = A;
		}
		String X = in.next();
	}
}
