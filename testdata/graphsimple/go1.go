package main

import "fmt"

func main() {
	var N, M int
	fmt.Scan(&N, &M)
	var U [M]int
	var V [M]int
	for i := 0; i < M; i++ {
		fmt.Scan(&U[i], &V[i])
	}
	
}
