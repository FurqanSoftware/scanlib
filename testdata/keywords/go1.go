package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var long, class, func_ int
	fmt.Fscan(in, &long, &class, &func_)
	main_ := make([]int, long)
	for lambda := 0; lambda < long; lambda++ {
		fmt.Fscan(in, &main_[lambda])
		class = class + main_[lambda]
	}
}
