package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	A := make([]int, 3)
	fmt.Fscan(in, &A[0], &A[1], &A[2])
}
