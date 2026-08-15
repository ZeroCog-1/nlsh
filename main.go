package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/zerocog-1/nlsh/internal/executor"
	"github.com/zerocog-1/nlsh/internal/ollama"
	"github.com/zerocog-1/nlsh/internal/safety"
	"github.com/zerocog-1/nlsh/internal/ui"
)

func main() {
	model := ollama.EnvOr("NLSH_MODEL", "qwen2.5-coder:7b")
	host := ollama.EnvOr("NLSH_OLLAMA_HOST", "http://ollama:11434")
	keepAlive := ollama.EnvOr("NLSH_KEEP_ALIVE", "5m")

	client := ollama.NewClient(host, model, keepAlive)

	// Request can come from args ("nlsh clean up my downloads folder")
	// or, if no args given, from an interactive prompt.
	var request string
	if len(os.Args) > 1 {
		request = strings.Join(os.Args[1:], " ")
	} else {
		var err error
		request, err = ui.Prompt()
		if err != nil {
			fmt.Fprintln(os.Stderr, "cancelled.")
			os.Exit(1)
		}
	}

	if strings.TrimSpace(request) == "" {
		fmt.Fprintln(os.Stderr, "no request given.")
		os.Exit(1)
	}

	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	fmt.Println("Thinking locally with", model, "...")
	suggestion, err := client.GenerateCommand(request, cwd)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	for {
		risk := safety.Assess(suggestion.Command)
		decision, cmd, err := ui.ReviewCommand(suggestion.Command, suggestion.Explanation, risk)
		if err != nil {
			fmt.Fprintln(os.Stderr, "cancelled.")
			os.Exit(1)
		}

		switch decision {
		case ui.Run:
			if err := executor.Run(cmd); err != nil {
				fmt.Fprintln(os.Stderr, "command failed:", err)
				os.Exit(1)
			}
			return
		case ui.Edit:
			suggestion.Command = cmd
			continue // re-show review screen with edited command + fresh risk assessment
		case ui.Cancel:
			fmt.Println("cancelled, nothing was run.")
			return
		}
	}
}
