package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var N, x int
	fmt.Fscan(in, &N, &x)
	for i := 0; i < N; i++ {
		var x string
		fmt.Fscan(in, &x)
	}
}
