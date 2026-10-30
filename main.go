package main

import (
	"fmt"
	"os"

	"wt-env/cmd"
)

func main() {
	if err := cmd.Execute(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "wt-env:", err)
		os.Exit(1)
	}
}
