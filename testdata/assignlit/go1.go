package main

import "fmt"

func main() {
	var N int
	fmt.Scan(&N)
	var s int
	var t int64
	var f float64
	s = 0
	t = 0
	f = 0
	for i := 0; i < N; i++ {
		var A int
		fmt.Scan(&A)
		s = s+A
		t = t+A
		f = A
	}
	var X string
	fmt.Scan(&X)
	
}
