package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "idempotent":
			cmd := exec.Command("go", "run", "idempotent/main.go")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
			return
		case "event-driven-architecture":
			cmd := exec.Command("go", "run", "event-driven-architecture/main.go")
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			cmd.Run()
			return
		}
	}

	fmt.Println("Available examples:")
	fmt.Println("  go run main.go idempotent")
	fmt.Println("  go run main.go event-driven-architecture")
}
