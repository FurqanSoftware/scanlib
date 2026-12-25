import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		double x = in.nextDouble();
		int k = in.nextInt();
		double y = 0, z = 0;
		y = Math.pow(x, k);
		z = Math.pow(x + 1, 0.5) / 2;
	}
}
