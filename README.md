# CodeAct Agent in Go

This is a standalone Go project that implements a simple agent following the "CodeAct" (code-as-action) paradigm.

## Overview
The agent uses executable code (Bash scripts) instead of specific function calls to achieve a given task. When provided with a task description, the agent:
1. Queries an LLM with the task.
2. The LLM generates a Bash script to achieve the goal or explore the environment.
3. The agent extracts the Bash script, saves it to a temporary file, and executes it.
4. The standard output and standard error from the execution are captured and fed back to the LLM.
5. This loop repeats until the LLM decides the task is completely achieved and outputs `<DONE>`.

## Design Choices
- **Language & Dependencies:** Written purely in Go. It relies only on standard libraries, such as `net/http` to communicate with the Gemini API, and `os/exec` to execute the scripts, avoiding heavily bloated third-party dependencies.
- **Action Mechanism:** The agent executes generated code natively using `bash`. This allows maximum flexibility as the LLM has access to any tool installed on the system (e.g., curl, grep, awk, node, python) and can install new ones if needed.
- **Model Agnostic API:** It uses the native Gemini REST API format, allowing you to use models like Google's `gemini-1.5-pro` or `gemini-2.5-flash` seamlessly.

## How to Build
Make sure you have Go installed, then clone/unzip this repository and run:
```bash
go mod tidy
go build -o codeact-agent main.go
```

## How to Run

1. Export your API Key for Gemini or use a .env instead:
```bash
export GEMINI_API_KEY="your-api-key-here"
```

2. *(Optional)* Change the model if desired:
```bash
export GEMINI_MODEL="gemini-1.5-pro"
```

3. Run the executable and pass the task you want the agent to achieve as the first argument:
```bash
go run main.go
```

The agent will iteratively output the scripts it runs and the results it gets back. Once it accomplishes the goal, it will print `[Agent] Goal achieved. Exiting.`.
