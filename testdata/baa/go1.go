package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var N int
	fmt.Fscan(in, &N)
	S := make([]string, N)
	for i := 0; i < N; i++ {
		fmt.Fscan(in, &S[i])
	}
}
