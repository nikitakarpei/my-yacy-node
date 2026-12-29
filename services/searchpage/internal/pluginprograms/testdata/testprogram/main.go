// Command testprogram is a plugin program whose commands behave well or badly on request.
package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

func main() {
	switch os.Args[1] {
	case "repeat_input":
		_, _ = io.Copy(os.Stdout, os.Stdin)
	case "write_unknown_field":
		fmt.Print(`{"text":"known","color":"red"}`)
	case "write_no_json":
		fmt.Print("not a document")
	case "write_diagnostics":
		fmt.Fprint(os.Stderr, "looked around")
		fmt.Print(`{}`)
	case "write_without_end":
		for {
			if _, err := fmt.Print(strings.Repeat("x", 1<<16)); err != nil {
				os.Exit(1)
			}
		}
	case "exit_with_failure":
		os.Exit(3)
	case "run_without_end":
		for {
		}
	case "fill_memory":
		var blocks [][]byte
		for {
			blocks = append(blocks, make([]byte, 1<<20))
		}
	case "describe_surroundings":
		_, fileError := os.ReadDir("/")
		fmt.Printf(`{"text":"environment %d, files %t, year %t, random %s"}`,
			len(os.Environ()), fileError == nil, time.Now().Year() > 2025, rand.Text())
	}
}
