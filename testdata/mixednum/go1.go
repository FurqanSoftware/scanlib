package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var N int
	var M int64
	var F float64
	fmt.Fscan(in, &N, &M, &F)
}
