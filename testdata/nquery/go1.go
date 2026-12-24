package main

import "fmt"

func main() {
	var N int
	fmt.Scan(&N)
	for i := 0; i < N; i++ {
		var q, l, h int
		var w string
		fmt.Scan(&q)
		if q==1 {
			fmt.Scan(&w)
		} else if q==2 {
			fmt.Scan(&l, &h)
		} else {
		}
	}
	
}
