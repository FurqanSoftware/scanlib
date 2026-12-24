package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var cs, n int
	fmt.Fscan(in, &cs)
	for i := 1; i < cs+1; i++ {
		fmt.Fscan(in, &n)
	}
}
