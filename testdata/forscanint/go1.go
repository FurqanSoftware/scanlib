package main

import (
	"fmt"
	"io"
)

func main() {
	var a, b int
	var n int
	for {
		if _, err := fmt.Scan(&a, &b); err == io.EOF {
			break
		}
		n = n+1
	}
	
}
