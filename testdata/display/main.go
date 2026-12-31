// A disposable CLI fixture for the display handoff regression.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func main() {
	if os.Args[1] == "run" {
		fmt.Println("missing git")
		os.Exit(1)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	path := filepath.Join(dir, "smith", "runs", os.Args[2], "report.json")
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	var report struct {
		ID, Outcome, Reason, NextAction string
		ActiveElapsed                   int64
		Delivery                        *struct{}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		log.Fatal(err)
	}
	// Store duration
	fmt.Println(report.ID, report.Outcome+":", report.Reason)
	fmt.Println("Cost: unavailable")
	fmt.Println("Report:", path)
	if report.NextAction != "" {
		fmt.Println(report.NextAction)
	}
	if report.Delivery != nil {
		fmt.Println("Candidate: /fixture/work")
		fmt.Println("Review: approve (checked)")
		fmt.Println("Delivery: demo (1/2 CI cycles)")
		fmt.Println("PR: https://github.com/Sagoito/smith/pull/7")
		fmt.Println("CI: abc run 42 attempt 1 success")
	}
	// Display duration
}
