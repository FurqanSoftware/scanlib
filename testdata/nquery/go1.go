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
	for i := 0; i < N; i++ {
		var q, l, h int
		var w string
		fmt.Fscan(in, &q)
		if q == 1 {
			fmt.Fscan(in, &w)
		} else if q == 2 {
			fmt.Fscan(in, &l, &h)
		} else {
		}
	}
}
