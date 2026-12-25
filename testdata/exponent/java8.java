import java.util.Scanner;

public class Solution {
	static long ipow(long base, long exp) {
		long result = 1;
		for (; exp > 0; exp >>= 1) {
			if ((exp & 1) == 1) {
				result *= base;
			}
			base *= base;
		}
		return result;
	}

	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int A = in.nextInt();
		int B = in.nextInt();
		int s = 0;
		s = (int) ipow(A, B);
	}
}
