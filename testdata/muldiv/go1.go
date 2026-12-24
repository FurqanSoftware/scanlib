package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var A, B, C, D int
	fmt.Fscan(in, &A, &B, &C, &D)
	var Af, Bf, Cf, Df float64
	fmt.Fscan(in, &Af, &Bf, &Cf, &Df)
	var T string
	if A*B == 0 {
		fmt.Fscan(in, &T)
	}
}
