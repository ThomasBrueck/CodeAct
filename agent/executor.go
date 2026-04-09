package agent

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
)

type BashExecutor struct{}

func NewBashExecutor() *BashExecutor {
	return &BashExecutor{}
}

func (e *BashExecutor) ExtractCommands(text string) string {
	var commands []string

	reBash := regexp.MustCompile("(?s)```bash\n?(.*?)\n?```")
	matches := reBash.FindAllStringSubmatch(text, -1)
	for _, m := range matches {
		commands = append(commands, strings.TrimSpace(m[1]))
	}

	if len(commands) == 0 {
		reGeneric := regexp.MustCompile("(?s)```(?:[a-zA-Z0-9]+)?\n?(.*?)\n?```")
		matchesGen := reGeneric.FindAllStringSubmatch(text, -1)
		for _, m := range matchesGen {
			commands = append(commands, strings.TrimSpace(m[1]))
		}
	}

	return strings.Join(commands, "\n")
}

func (e *BashExecutor) Execute(script string) (string, error) {
	tmpfile, err := os.CreateTemp("", "codeact-script-*.sh")
	if err != nil {
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(script)); err != nil {
		return "", fmt.Errorf("failed to write script to temp file: %w", err)
	}
	if err := tmpfile.Close(); err != nil {
		return "", fmt.Errorf("failed to close temp file: %w", err)
	}

	cmd := exec.Command("bash", tmpfile.Name())

	cwd, _ := os.Getwd()
	cmd.Dir = cwd

	outputBytes, err := cmd.CombinedOutput()
	output := string(outputBytes)

	if err != nil {
		return fmt.Sprintf("Script failed with error: %v\nOutput:\n%s", err, output), err
	}

	if strings.TrimSpace(output) == "" {
		return "(Command executed successfully with no output)", nil
	}

	return output, nil
}
