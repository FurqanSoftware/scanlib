package main

import (
	"fmt"
	"io"
)

func main() {
	var S string
	for {
		if _, err := fmt.Scanln(&S); err == io.EOF {
			break
		}
	}
	
}
