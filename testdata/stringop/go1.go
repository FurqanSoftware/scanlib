package main

import "fmt"

func main() {
	var N, Q int
	fmt.Scan(&N, &Q)
	for i := 0; i < N-1; i++ {
		var U, V int
		fmt.Scan(&U, &V)
	}
	for i := 0; i < Q; i++ {
		var op string
		fmt.Scan(&op)
		var A, B int
		if op=="Add" {
			fmt.Scan(&A, &B)
		} else if op=="Remove" {
			fmt.Scan(&A, &B)
		}
	}
	
}
