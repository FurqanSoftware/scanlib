package main

import (
	"bufio"
	"fmt"
	"os"
)

func ipow[T int | int64](base, exp T) T {
	result := T(1)
	for ; exp > 0; exp >>= 1 {
		if exp&1 == 1 {
			result *= base
		}
		base *= base
	}
	return result
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var A, B int
	fmt.Fscan(in, &A, &B)
	var s int
	_ = s
	s = ipow(A, B)
}
