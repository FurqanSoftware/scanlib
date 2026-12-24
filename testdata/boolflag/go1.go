package main

import "fmt"

func main() {
	var N int
	fmt.Scan(&N)
	var big, odd bool
	var M int64
	if N>1000 {
		big = true
		var A [N]int
		for i := 0; i < N; i++ {
			fmt.Scan(&A[i])
		}
	} else if N==0||N==1 {
		big = false
	} else {
		fmt.Scan(&M)
		odd = M-5000000000/2*2!=M-5000000000
	}
	
}
