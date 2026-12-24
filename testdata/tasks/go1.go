package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewReader(os.Stdin)

	var T int
	fmt.Fscan(in, &T)
	for i := 0; i < T; i++ {
		var n int
		fmt.Fscan(in, &n)
		for j := 0; j < n; j++ {
			var k string
			var m int
			fmt.Fscan(in, &k, &m)
			d := make([]string, m)
			for u := 0; u < m; u++ {
				fmt.Fscan(in, &d[u])
			}
		}
		var q int
		fmt.Fscan(in, &q)
		for j := 0; j < q; j++ {
			var k string
			fmt.Fscan(in, &k)
		}
	}
}
