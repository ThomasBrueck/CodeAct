package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"code-act-style/agent"
)

func loadEnv() {
	file, err := os.Open(".env")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
			if os.Getenv(key) == "" {
				os.Setenv(key, val)
			}
		}
	}
}

func main() {
	loadEnv()

	var task string
	if len(os.Args) < 2 {
		fmt.Println("Write what do you want the agent to do:")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			task = scanner.Text()
		}
		if strings.TrimSpace(task) == "" {
			fmt.Println("You didn't provide a task. Exiting...")
			os.Exit(1)
		}
	} else {
		task = os.Args[1]
	}

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: GEMINI_API_KEY environment variable is not set.")
		os.Exit(1)
	}

	llm := agent.NewGeminiClient(apiKey)
	executor := agent.NewBashExecutor()

	codeAgent := agent.NewAgent(llm, executor)

	fmt.Printf("[Main] Starting agent with task: %s\n", task)
	err := codeAgent.Run(task)
	if err != nil {
		fmt.Printf("[Main] Agent stopped with error: %v\n", err)
		os.Exit(1)
	}
}
