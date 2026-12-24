package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var A, B int
	fmt.Fscan(in, &A, &B)
	var lo int
	_ = lo
	var hi int
	_ = hi
	lo = min(A, B)
	hi = max(A, B)
}
