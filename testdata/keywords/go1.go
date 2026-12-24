package main

import "fmt"

func main() {
	var long, class, func int
	fmt.Scan(&long, &class, &func)
	var main [long]int
	for lambda := 0; lambda < long; i++ {
		fmt.Scan(&main[lambda])
		class = class+main[lambda]
	}
	
}
