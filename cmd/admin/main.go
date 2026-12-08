package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "migrate":
		fmt.Println("migration command is not configured")
	case "reconcile":
		fmt.Println("reconciliation command is not configured")
	case "dlq-replay":
		fmt.Println("DLQ replay command is not configured")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println("usage: admin <migrate|reconcile|dlq-replay>")
}
