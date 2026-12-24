package service

import (
	"bytes"
	"encoding/json"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/apicompat"
	"github.com/Wei-Shaw/sub2api/internal/pkg/upstreambrand"
)

const (
	openAICompatClaudeCodeTodoGuardMarker = "<sub2api-claude-code-todo-guard>"
	openAICompatClaudeCodeTodoGuardText   = openAICompatClaudeCodeTodoGuardMarker + "\nWhen using Claude Code todo or task tracking tools, keep the visible task list consistent. Do not send final or summary text while any item remains in_progress. Before finishing, asking the user to choose, or reporting a blocker, update the todo list so completed work is completed and deferred work is pending/open; leave an item in_progress only when active work will continue in the same turn.\n</sub2api-claude-code-todo-guard>"
)

func currentOpenAICompatClaudeCodeTodoGuardMarker() string {
	return "<" + upstreambrand.Get() + "-claude-code-todo-guard>"
}

func currentOpenAICompatClaudeCodeTodoGuardText() string {
	tag := upstreambrand.Get()
	return "<" + tag + "-claude-code-todo-guard>\nWhen using Claude Code todo or task tracking tools, keep the visible task list consistent. Do not send final or summary text while any item remains in_progress. Before finishing, asking the user to choose, or reporting a blocker, update the todo list so completed work is completed and deferred work is pending/open; leave an item in_progress only when active work will continue in the same turn.\n</" + tag + "-claude-code-todo-guard>"
}

func bodyContainsOpenAICompatClaudeCodeTodoGuard(body []byte) bool {
	marker := currentOpenAICompatClaudeCodeTodoGuardMarker()
	if bytes.Contains(body, []byte(marker)) {
		return true
	}
	return marker != openAICompatClaudeCodeTodoGuardMarker && bytes.Contains(body, []byte(openAICompatClaudeCodeTodoGuardMarker))
}

func inputContainsOpenAICompatClaudeCodeTodoGuard(input []any) bool {
	marker := currentOpenAICompatClaudeCodeTodoGuardMarker()
	if inputContainsText(input, marker) {
		return true
	}
	return marker != openAICompatClaudeCodeTodoGuardMarker && inputContainsText(input, openAICompatClaudeCodeTodoGuardMarker)
}

func responsesInputItemsContainOpenAICompatClaudeCodeTodoGuard(items []apicompat.ResponsesInputItem) bool {
	marker := currentOpenAICompatClaudeCodeTodoGuardMarker()
	if responsesInputItemsContainText(items, marker) {
		return true
	}
	return marker != openAICompatClaudeCodeTodoGuardMarker && responsesInputItemsContainText(items, openAICompatClaudeCodeTodoGuardMarker)
}

func appendOpenAICompatClaudeCodeTodoGuard(req *apicompat.ResponsesRequest) bool {
	if req == nil || len(req.Input) == 0 {
		return false
	}

	var items []apicompat.ResponsesInputItem
	if err := json.Unmarshal(req.Input, &items); err != nil {
		return false
	}
	if len(items) == 0 || responsesInputItemsContainOpenAICompatClaudeCodeTodoGuard(items) {
		return false
	}

	content, err := json.Marshal([]apicompat.ResponsesContentPart{{
		Type: "input_text",
		Text: currentOpenAICompatClaudeCodeTodoGuardText(),
	}})
	if err != nil {
		return false
	}

	guard := apicompat.ResponsesInputItem{
		Type:    "message",
		Role:    "developer",
		Content: content,
	}

	insertAt := 0
	for insertAt < len(items) && items[insertAt].Type == "message" && items[insertAt].Role == "developer" {
		insertAt++
	}

	items = append(items, apicompat.ResponsesInputItem{})
	copy(items[insertAt+1:], items[insertAt:])
	items[insertAt] = guard

	input, err := json.Marshal(items)
	if err != nil {
		return false
	}
	req.Input = input
	return true
}

func appendOpenAICompatClaudeCodeTodoGuardToRequestBody(reqBody map[string]any) bool {
	if reqBody == nil {
		return false
	}

	input, ok := reqBody["input"].([]any)
	if !ok || len(input) == 0 || inputContainsOpenAICompatClaudeCodeTodoGuard(input) {
		return false
	}

	guard := map[string]any{
		"type": "message",
		"role": "developer",
		"content": []any{
			map[string]any{
				"type": "input_text",
				"text": currentOpenAICompatClaudeCodeTodoGuardText(),
			},
		},
	}

	insertAt := 0
	for insertAt < len(input) {
		item, ok := input[insertAt].(map[string]any)
		if !ok || strings.TrimSpace(firstNonEmptyString(item["type"])) != "message" || strings.TrimSpace(firstNonEmptyString(item["role"])) != "developer" {
			break
		}
		insertAt++
	}

	input = append(input, nil)
	copy(input[insertAt+1:], input[insertAt:])
	input[insertAt] = guard
	reqBody["input"] = input
	return true
}

func responsesInputItemsContainText(items []apicompat.ResponsesInputItem, needle string) bool {
	needle = strings.TrimSpace(needle)
	if needle == "" {
		return false
	}
	for _, item := range items {
		if strings.Contains(string(item.Content), needle) {
			return true
		}
	}
	return false
}

func inputContainsText(input []any, needle string) bool {
	needle = strings.TrimSpace(needle)
	if needle == "" {
		return false
	}
	for _, item := range input {
		b, err := json.Marshal(item)
		if err == nil && strings.Contains(string(b), needle) {
			return true
		}
	}
	return false
}
