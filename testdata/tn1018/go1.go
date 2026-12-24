package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var T int
	fmt.Fscan(in, &T)
	for i := 0; i < T; i++ {
		var N int64
		fmt.Fscan(in, &N)
	}
}
