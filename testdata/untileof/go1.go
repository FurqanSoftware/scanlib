package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var cmd string
	for {
		if _, err := fmt.Fscan(in, &cmd); err != nil {
			break
		}
		var param int
		if cmd == "PUSH" || cmd == "REPEAT" {
			fmt.Fscan(in, &param)
		}
		if cmd == "REPEAT" {
		}
	}
}
