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
	var s int
	var t int64
	var f float64
	_ = f
	s = 0
	t = 0
	f = 0
	for i := 0; i < N; i++ {
		var A int
		fmt.Fscan(in, &A)
		s = s + A
		t = t + int64(A)
		f = float64(A)
	}
	var X string
	fmt.Fscan(in, &X)
}
