import java.util.Scanner;

public class Solution {
	public static void main(String[] args) {
		Scanner in = new Scanner(System.in);

		String cmd = "";
		while (in.hasNext()) {
			cmd = in.next();
			int param = 0;
			if (cmd.equals("PUSH") || cmd.equals("REPEAT")) {
				param = in.nextInt();
			}
		}
	}
}
