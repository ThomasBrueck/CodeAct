package agent

import (
	"fmt"
	"strings"
)

const SystemPrompt = "You are an automated CodeAct AI agent that achieves user goals by writing and executing bash scripts.\n" +
	"You can iteratively write a bash script, execute it, see the result, and decide what to do next.\n\n" +
	"When you want to execute a bash command, output it inside a markdown bash block, like this:\n" +
	"```bash\n" +
	"echo \"Hello World\"\n" +
	"```\n\n" +
	"The system will execute the bash code and provide you with its output (stdout and stderr).\n" +
	"If the output contains an error, attempt to fix the error in your next output.\n" +
	"You have access to the full bash shell environment. Feel free to use tools like curl, jq, sed, awk, etc., if needed, or interact with files.\n\n" +
	"When you believe the user's goal has been completely achieved, output exactly: <DONE>\n" +
	"DO NOT output <DONE> if you still need to execute commands to achieve the goal."

type Agent struct {
	llm      LLM
	executor Executor
}

func NewAgent(llm LLM, executor Executor) *Agent {
	return &Agent{
		llm:      llm,
		executor: executor,
	}
}

func (a *Agent) Run(task string) error {
	messages := []ModelMessage{
		{Role: "system", Content: SystemPrompt},
		{Role: "user", Content: fmt.Sprintf("Task: %s\nPlease start by outputting a bash script to accomplish this or to explore the environment.", task)},
	}

	maxIterations := 15
	for i := 0; i < maxIterations; i++ {
		fmt.Printf("\n[Agent] Thinking (iteration %d)...\n", i+1)
		response, err := a.llm.Chat(messages)
		if err != nil {
			return fmt.Errorf("LLM error: %w", err)
		}

		fmt.Printf("\n[LLM Output]:\n%s\n", response)
		messages = append(messages, ModelMessage{Role: "assistant", Content: response})

		bashCode := a.executor.ExtractCommands(response)
		if bashCode != "" {
			fmt.Printf("\n[Agent] Executing scripts...\n")
			output, _ := a.executor.Execute(bashCode)

			fmt.Printf("\n[Execution Output]:\n%s\n", output)

			if len(output) > 4000 {
				output = output[:4000] + "\n... (output truncated)"
			}

			messages = append(messages, ModelMessage{
				Role:    "user",
				Content: fmt.Sprintf("Execution result:\n%s", output),
			})
		} else if !strings.Contains(response, "<DONE>") {
			fmt.Println("[Agent] No bash script found in the response. Prompting LLM to provide code or finish...")
			messages = append(messages, ModelMessage{
				Role:    "user",
				Content: "No bash block was found in your previous response. If the task is finished, output <DONE>. Otherwise, provide exactly one bash block enclosed in ```bash ... ``` to be executed.",
			})
		}

		if strings.Contains(response, "<DONE>") {
			fmt.Println("\n[Agent] Goal achieved. Exiting.")
			return nil
		}
	}

	return fmt.Errorf("max iterations reached without seeing <DONE>")
}
