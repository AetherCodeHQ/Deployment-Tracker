package main

import (
	"fmt"
	"os"
)

// deployment_tracker - Track deployments across envs
func deployment_tracker(path string) {
	fmt.Println("========================================")
	fmt.Println("  Deployment-Tracker")
	fmt.Println("  Track deployments across envs")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	deployment_tracker(path)
}
