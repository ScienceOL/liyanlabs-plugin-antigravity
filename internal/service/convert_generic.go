package service

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
)

func convertGenericStep(step daemon.TrajectoryStep, stepIdx int, stepStatus string, createdAt string) []ThreadItemDTO {
	toolName := ""
	var parsedArgs any
	if step.Metadata.ToolCall != nil {
		toolName = strings.TrimSpace(step.Metadata.ToolCall.Name)
		if rawArgs := strings.TrimSpace(step.Metadata.ToolCall.ArgumentsJSON); rawArgs != "" {
			_ = json.Unmarshal([]byte(rawArgs), &parsedArgs)
		}
	}
	if parsedArgs == nil && step.Generic != nil && step.Generic.Args != nil {
		parsedArgs = step.Generic.Args
	}

	var sri *daemon.StepRenderInfo
	output := ""
	var resultVal any
	if step.Generic != nil && step.Generic.Result != nil {
		sri = step.Generic.Result.StepRenderInfo
		output = strings.TrimSpace(step.Generic.Result.Output)
		resultVal = step.Generic.Result.Result
	}

	if sri != nil && sri.Hidden && output == "" && resultVal == nil {
		return nil
	}

	// Check rich contentBlocks for terminal commands or markdown outputs.
	var terminal *daemon.StepRenderTerminalBlock
	var markdownBlocks []string
	if sri != nil {
		if md := strings.TrimSpace(sri.Markdown); md != "" {
			markdownBlocks = append(markdownBlocks, md)
		}
		for i := range sri.ContentBlocks {
			blk := &sri.ContentBlocks[i]
			if blk.Terminal != nil && terminal == nil {
				terminal = blk.Terminal
			}
			if md := strings.TrimSpace(blk.Markdown); md != "" {
				markdownBlocks = append(markdownBlocks, md)
			}
		}
	}

	if terminal != nil {
		cmd := strings.TrimSpace(terminal.Command)
		title := firstNonEmpty(renderTitlePartsText(sri), firstLinePreview(cmd, 80))
		if title == "" {
			title = "Command"
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-cmd", stepIdx),
			StepIndex: stepIdx,
			Kind:      "command",
			Status:    stepStatus,
			Title:     title,
			Command:   cmd,
			CWD:       strings.TrimSpace(terminal.CWD),
			ExitCode:  terminal.ExitCode,
			Output:    firstNonEmpty(terminal.Output, output),
			CreatedAt: createdAt,
		}}
	}

	// Check titleParts for structured file or subagent references.
	if sri != nil {
		for _, part := range sri.TitleParts {
			if part.File != nil && strings.TrimSpace(part.File.URI) != "" {
				filePath := discovery.FileURIToPath(part.File.URI)
				title := filepath.Base(filePath)
				if title == "" || title == "." {
					title = firstNonEmpty(sri.TitlePrefix, toolName, "File")
				}
				summary := formatFileRangeSummary(part.File.StartLine, part.File.EndLine, part.File.TotalLines, sri.TitlePrefix)
				kind := "file_view"
				if sri.AggregationKey == "edits" || toolName == "edit_file" || toolName == "write_file" {
					kind = "code_edit"
				}
				return []ThreadItemDTO{{
					ID:        fmt.Sprintf("step-%d-file", stepIdx),
					StepIndex: stepIdx,
					Kind:      kind,
					Status:    stepStatus,
					Title:     title,
					FilePath:  filePath,
					Summary:   summary,
					Output:    firstNonEmpty(output, strings.Join(markdownBlocks, "\n\n")),
					CreatedAt: createdAt,
				}}
			}
			if part.Agent != nil {
				agentTitle := firstNonEmpty(part.Agent.Title, part.Agent.Subtitle, "Subagent")
				summary := part.Agent.Subtitle
				if summary == agentTitle {
					summary = ""
				}
				return []ThreadItemDTO{{
					ID:        fmt.Sprintf("step-%d-subagent", stepIdx),
					StepIndex: stepIdx,
					Kind:      "subagent",
					Status:    stepStatus,
					Title:     agentTitle,
					Summary:   firstNonEmpty(summary, sri.TitlePrefix),
					CreatedAt: createdAt,
				}}
			}
		}

		if sri.AggregationKey == "web" || toolName == "search_web" {
			query := firstNonEmpty(renderTitlePartsText(sri), sri.Title)
			if query != "" {
				return []ThreadItemDTO{{
					ID:        fmt.Sprintf("step-%d-web", stepIdx),
					StepIndex: stepIdx,
					Kind:      "web_search",
					Status:    stepStatus,
					Title:     firstLinePreview(query, 80),
					Query:     query,
					Summary:   firstNonEmpty(output, strings.Join(markdownBlocks, "\n\n")),
					CreatedAt: createdAt,
				}}
			}
		}
	}

	title := ""
	if sri != nil {
		title = strings.TrimSpace(sri.Title)
		if title == "" {
			partText := renderTitlePartsText(sri)
			if sri.TitlePrefix != "" && partText != "" {
				title = strings.TrimSpace(sri.TitlePrefix) + ": " + partText
			} else {
				title = firstNonEmpty(partText, sri.TitlePrefix)
			}
		}
	}
	if title == "" {
		title = toolName
	}
	combinedOutput := firstNonEmpty(output, strings.Join(markdownBlocks, "\n\n"))
	if combinedOutput == "" && resultVal != nil {
		if str, ok := resultVal.(string); ok {
			combinedOutput = strings.TrimSpace(str)
		}
	}
	if title == "" && combinedOutput == "" && parsedArgs == nil && resultVal == nil {
		return nil
	}
	if title == "" {
		title = "Tool step"
	}
	var itemResult any
	if combinedOutput == "" {
		itemResult = resultVal
	}
	return []ThreadItemDTO{{
		ID:        fmt.Sprintf("step-%d-tool", stepIdx),
		StepIndex: stepIdx,
		Kind:      "tool",
		Status:    stepStatus,
		Title:     firstLinePreview(title, 100),
		Summary:   firstLinePreview(combinedOutput, 120),
		Arguments: parsedArgs,
		Result:    itemResult,
		Output:    combinedOutput,
		CreatedAt: createdAt,
	}}
}

func renderTitlePartsText(sri *daemon.StepRenderInfo) string {
	if sri == nil || len(sri.TitleParts) == 0 {
		return ""
	}
	parts := make([]string, 0, len(sri.TitleParts))
	for _, part := range sri.TitleParts {
		if t := strings.TrimSpace(part.Text); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func formatFileRangeSummary(startLine int, endLine int, totalLines int, prefix string) string {
	if startLine > 0 && endLine >= startLine {
		return fmt.Sprintf("L%d-L%d", startLine, endLine)
	}
	if totalLines > 0 {
		return fmt.Sprintf("%d lines", totalLines)
	}
	return strings.TrimSpace(prefix)
}

func isScriptOpenerLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || trimmed == "@'" || trimmed == `@"` {
		return true
	}
	lower := strings.ToLower(trimmed)
	return strings.HasPrefix(lower, "cat <<") || strings.HasPrefix(lower, "python - <<") || strings.HasPrefix(lower, "<<'") || strings.HasPrefix(lower, "<<\"")
}

func firstLinePreview(raw string, maxLen int) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	chosen := ""
	for _, line := range strings.Split(trimmed, "\n") {
		candidate := strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if candidate == "" {
			continue
		}
		if chosen == "" {
			chosen = candidate
		}
		if !isScriptOpenerLine(candidate) {
			chosen = candidate
			break
		}
	}
	if chosen == "" {
		return ""
	}
	chosen = strings.Join(strings.Fields(chosen), " ")
	if maxLen <= 0 || len(chosen) <= maxLen {
		return chosen
	}
	cut := maxLen
	for cut > 0 && !utf8.RuneStart(chosen[cut]) {
		cut--
	}
	return strings.TrimSpace(chosen[:cut]) + "…"
}
