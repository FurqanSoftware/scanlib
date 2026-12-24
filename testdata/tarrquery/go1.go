package main

import "fmt"

func main() {
	var T int
	fmt.Scan(&T)
	for i := 0; i < T; i++ {
		var n, q int
		fmt.Scan(&n, &q)
		var A [n]int
		for j := 0; j < n; i++ {
			fmt.Scan(&A[j])
		}
		for j := 0; j < q; i++ {
			var c, x, y, idx int
			fmt.Scan(&c)
			if c==1 {
				fmt.Scan(&x, &y)
			} else if c==2 {
				fmt.Scan(&idx)
			}
		}
	}
	
}
