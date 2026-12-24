package main

import (
	"fmt"
	"math"
)

func main() {
	var x float64
	var k int
	fmt.Scan(&x, &k)
	var y, z float64
	y = math.Pow(float64(x), float64(k))
	z = math.Pow(float64(x+1), float64(0.500000))/2
	
}
