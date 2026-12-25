import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int A = in.nextInt();
		int B = in.nextInt();
		int lo = 0;
		int hi = 0;
		lo = Math.min(A, B);
		hi = Math.max(A, B);
	}
}
