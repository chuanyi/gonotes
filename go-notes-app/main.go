package main

import (
	"fmt"
	"os"
	"strings"

	"go-notes-app/internal/clipapp"
	"go-notes-app/internal/nativeui"
	"go-notes-app/internal/winstartup"
)

func main() {
	if len(os.Args) > 1 && clipCommand(os.Args[1]) {
		var note string
		args := os.Args[1:]
		err := clipapp.Run(args, func(path string) { note = path })
		if err != nil {
			fmt.Fprintln(os.Stderr, "GoNotes:", err)
			if len(args) < 2 || args[len(args)-2] != "handle-uri" {
				os.Exit(1)
			}
			note = clipapp.DesktopErrorArgument(err)
		} else if note != "" && clipapp.StickyArgument([]string{note}) == "" {
			note = clipapp.DesktopFileArgument(note)
		}
		if note == "" {
			return
		}
		// Pass the saved file or the staged sticky request to the main instance.
		os.Args = []string{os.Args[0], note}
	}
	if err := winstartup.Prepare(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	nativeui.Run()
}

func clipCommand(arg string) bool {
	switch arg {
	case "register", "unregister", "status", "handle-uri", "help", "-h", "--help", "--config", "-config":
		return true
	}
	return strings.HasPrefix(arg, "--config=") || strings.HasPrefix(arg, "-config=")
}
