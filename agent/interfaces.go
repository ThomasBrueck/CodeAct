package agent

type ModelMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LLM interface {
	Chat(messages []ModelMessage) (string, error)
}

type Executor interface {
	ExtractCommands(text string) string
	Execute(script string) (string, error)
}
