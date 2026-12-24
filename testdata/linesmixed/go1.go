package main

import "fmt"

func main() {
	var N int
	fmt.Scan(&N)
	var title string
	fmt.Scanln(&title)
	var L [N]string
	for i := 0; i < N; i++ {
		var k int
		fmt.Scan(&k)
		fmt.Scanln(&L[i])
	}
	
}
