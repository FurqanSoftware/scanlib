package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var n, i int
	fmt.Fscan(in, &n, &i)
	A := make([]int, n)
	fmt.Fscan(in, &A[i])
}
