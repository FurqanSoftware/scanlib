package main

import "fmt"

func main() {
	var N, Q int
	fmt.Scan(&N, &Q)
	var A [N]int
	for i := 0; i < N; i++ {
		fmt.Scan(&A[i])
	}
	for i := 0; i < Q; i++ {
		var q, P, C, L, R, K int
		fmt.Scan(&q)
		if q==1 {
			fmt.Scan(&P, &C)
		} else if q==2 {
			fmt.Scan(&L, &R, &K)
		}
	}
	
}
