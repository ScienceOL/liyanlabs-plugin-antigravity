package sessions

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
)

type TranscriptToolCall struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Arguments any    `json:"arguments,omitempty"`
}

type TranscriptEntry struct {
	StepIndex       int                  `json:"step_index"`
	Source          string               `json:"source,omitempty"`
	Type            string               `json:"type"`
	Status          string               `json:"status,omitempty"`
	CreatedAt       string               `json:"created_at,omitempty"`
	Model           string               `json:"model,omitempty"`
	InputTokens     daemon.FlexInt64     `json:"input_tokens,omitempty"`
	OutputTokens    daemon.FlexInt64     `json:"output_tokens,omitempty"`
	CacheReadTokens daemon.FlexInt64     `json:"cache_read_tokens,omitempty"`
	Thinking        string               `json:"thinking,omitempty"`
	Response        string               `json:"response,omitempty"`
	Content         any                  `json:"content,omitempty"`
	Text            string               `json:"text,omitempty"`
	Error           any                  `json:"error,omitempty"`
	ToolCalls       []TranscriptToolCall `json:"tool_calls,omitempty"`
}

func TranscriptPath(homeDir string, conversationID string) (string, error) {
	if err := ValidateConversationID(conversationID); err != nil {
		return "", err
	}
	return containedPath(filepath.Join(homeDir, "brain"), conversationID, ".system_generated", "logs", "transcript_full.jsonl")
}

func ReadTranscript(homeDir string, conversationID string) ([]TranscriptEntry, error) {
	path, err := TranscriptPath(homeDir, conversationID)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	entries := make([]TranscriptEntry, 0, 64)
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64<<10), 8<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var entry TranscriptEntry
		if json.Unmarshal([]byte(line), &entry) != nil {
			continue
		}
		entries = append(entries, entry)
	}
	if err := scanner.Err(); err != nil {
		return entries, err
	}
	return entries, nil
}

func ExtractEntryText(raw any) string {
	switch typed := raw.(type) {
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		for _, key := range []string{"text", "response", "shortError", "userErrorMessage", "message", "output", "title"} {
			if val, ok := typed[key].(string); ok && strings.TrimSpace(val) != "" {
				return strings.TrimSpace(val)
			}
		}
		if items, ok := typed["items"].([]any); ok {
			parts := make([]string, 0, len(items))
			for _, item := range items {
				if text := ExtractEntryText(item); text != "" {
					parts = append(parts, text)
				}
			}
			return strings.Join(parts, "\n")
		}
		encoded, err := json.Marshal(typed)
		if err == nil {
			return string(encoded)
		}
	case []any:
		parts := make([]string, 0, len(typed))
		for _, elem := range typed {
			if text := ExtractEntryText(elem); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, "\n")
	}
	return ""
}
