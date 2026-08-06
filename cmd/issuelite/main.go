package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}
	switch os.Args[1] {
	case "version":
		fmt.Println("IssueLite v0.1")
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println(`IssueLite commands:
	version
	`)
}
