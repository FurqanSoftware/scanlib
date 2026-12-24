package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var x float64
	var k int
	fmt.Fscan(in, &x, &k)
	var y, z float64
	_ = y
	_ = z
	y = math.Pow(x, float64(k))
	z = math.Pow(x+1, 0.5) / 2
}
