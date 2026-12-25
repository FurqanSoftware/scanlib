package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var R, C int
	fmt.Fscan(in, &R, &C)
	for i := 0; i < R; i++ {
		for j := 0; j < C; j++ {
			var X string
			fmt.Fscan(in, &X)
		}
	}
}
