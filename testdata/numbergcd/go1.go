package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var A, B, G int
	fmt.Fscan(in, &A, &B, &G)
	var P, Q int
	fmt.Fscan(in, &P, &Q)
}
