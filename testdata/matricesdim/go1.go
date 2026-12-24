package main

import "fmt"

func main() {
	var R, C int
	fmt.Scan(&R, &C)
	var G [R]string
	for i := 0; i < R; i++ {
		fmt.Scan(&G[i])
	}
	
}
