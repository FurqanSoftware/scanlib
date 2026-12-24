package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)
	var A [n]int
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	
}
