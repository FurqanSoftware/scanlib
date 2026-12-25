import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		int N = in.nextInt();
		in.nextLine();
		String title = in.nextLine();
		String[] L = new String[N];
		for (int i = 0; i < N; ++i) {
			int k = in.nextInt();
			in.nextLine();
			L[i] = in.nextLine();
		}
	}
}
