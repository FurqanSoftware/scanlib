package main

import "fmt"

func main() {
	var N int
	fmt.Scan(&N)
	for i := 0; i < N; i++ {
		var G string
		fmt.Scanln(&G)
	}
	var Q int
	fmt.Scan(&Q)
	for i := 0; i < Q; i++ {
		var Ql string
		fmt.Scanln(&Ql)
		var Qr string
		fmt.Scanln(&Qr)
	}
	
}
