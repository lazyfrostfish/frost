// Orbit is an IDE with a native Go interface drawn by mygo and whose
// services live in Go: files, search, Git, diagnostics and running code.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"orbit/internal/appui"
	"orbit/internal/orbit"
)

func main() {
	hideOwnConsole()
	root := ""
	if v := os.Getenv("ORBIT_ROOT"); v != "" {
		root = v
	}
	args := os.Args[1:]
	for _, a := range args {
		switch a {
		case "--version", "-version":
			fmt.Println("Orbit " + orbit.Version)
			return
		case "--bench":
			if err := appui.RunBench(os.Stdout); err != nil {
				fmt.Fprintln(os.Stderr, "orbit bench:", err)
				os.Exit(1)
			}
			return
		}
	}
	for i := 0; i < len(args); i++ {
		if args[i] == "--root" && i+1 < len(args) {
			root = args[i+1]
			i++
		} else if !strings.HasPrefix(args[i], "-") && args[i] != "" {
			root = args[i]
		}
	}
	if root != "" {
		if abs, err := filepath.Abs(root); err == nil {
			if st, err := os.Stat(abs); err == nil && st.IsDir() {
				root = abs
			} else {
				root = ""
			}
		}
	}

	svc := orbit.New()
	if err := appui.Run(svc, root); err != nil {
		fmt.Fprintln(os.Stderr, "orbit:", err)
		os.Exit(1)
	}
}
