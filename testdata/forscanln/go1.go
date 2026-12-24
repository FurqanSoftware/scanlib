package main

import (
	"bufio"
	"os"
	"strings"
)

func readLine(in *bufio.Reader) (string, error) {
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSuffix(line, "\n"), nil
}

func main() {
	in := bufio.NewReader(os.Stdin)

	var S string
	_ = S
	for {
		var err error
		if S, err = readLine(in); err != nil {
			break
		}
	}
}
