package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	type Deploy struct {
		Version string
		Env     string
		Status  string
		Time    time.Time
	}
	deploys := []Deploy{
		{"v2.3.1", "production", "active", now.Add(-24 * time.Hour)},
		{"v2.3.0", "production", "rolled-back", now.Add(-72 * time.Hour)},
		{"v2.3.2-rc1", "staging", "active", now.Add(-2 * time.Hour)},
		{"v2.4.0-dev", "dev", "active", now.Add(-30 * time.Minute)},
	}
	fmt.Println("Deployment Tracker")
	fmt.Println("==================")
	for _, d := range deploys {
		ago := now.Sub(d.Time).Truncate(time.Minute)
		fmt.Printf("  %-12s %-10s %-15s %s ago\n", d.Version, d.Env, d.Status, ago)
	}
	fmt.Printf("\nTotal deployments tracked: %d\n", len(deploys))
	fmt.Printf("Last deploy: %s\n", deploys[0].Version)
}
