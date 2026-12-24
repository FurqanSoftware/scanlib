package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var S string
	fmt.Fscan(in, &S)
	var T string
	fmt.Fscan(in, &T)
}
