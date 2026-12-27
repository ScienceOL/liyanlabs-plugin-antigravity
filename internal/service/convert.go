package service

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/sessions"
)

func NormalizeRunState(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "RUN_STATE_RUNNING", "CASCADE_RUN_STATUS_RUNNING", "RUNNING", "ACTIVE":
		return "running"
	case "RUN_STATE_CANCELLING", "RUN_STATE_CANCELING", "CANCELLING", "CANCELING":
		return "cancelling"
	case "CASCADE_RUN_STATUS_WAITING_FOR_USER", "CORTEX_STEP_STATUS_WAITING", "WAITING", "WAITING_FOR_USER":
		return "waiting"
	default:
		return "idle"
	}
}

func NormalizeStepStatus(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "CORTEX_STEP_STATUS_DONE", "DONE", "COMPLETED":
		return "completed"
	case "CORTEX_STEP_STATUS_RUNNING", "CORTEX_STEP_STATUS_PENDING", "RUNNING", "PENDING", "IN_PROGRESS":
		return "running"
	case "CORTEX_STEP_STATUS_WAITING", "WAITING":
		return "waiting"
	case "CORTEX_STEP_STATUS_ERROR", "ERROR", "FAILED":
		return "error"
	case "CORTEX_STEP_STATUS_CANCELLED", "CORTEX_STEP_STATUS_CANCELED", "CANCELLED", "CANCELED":
		return "cancelled"
	default:
		return "completed"
	}
}

func EncodeApprovalID(kind string, trajectoryID string, stepIndex int) string {
	cleanKind := strings.TrimSpace(kind)
	if cleanKind == "" {
		cleanKind = "approval"
	}
	return fmt.Sprintf("%s|%s|%d", cleanKind, strings.TrimSpace(trajectoryID), stepIndex)
}

func ParseApprovalID(approvalID string) (kind string, trajectoryID string, stepIndex int, ok bool) {
	parts := strings.Split(strings.TrimSpace(approvalID), "|")
	if len(parts) != 3 {
		return "", "", 0, false
	}
	idx, err := strconv.Atoi(parts[2])
	if err != nil || idx < 0 {
		return "", "", 0, false
	}
	return parts[0], parts[1], idx, true
}

func ConvertTrajectorySteps(steps []daemon.TrajectoryStep, fallbackTrajectoryID string) ([]ThreadTurnDTO, []PendingApprovalDTO, string) {
	trajectoryID := strings.TrimSpace(fallbackTrajectoryID)
	for _, step := range steps {
		if step.Metadata.SourceTrajectoryStepInfo != nil && strings.TrimSpace(step.Metadata.SourceTrajectoryStepInfo.TrajectoryID) != "" {
			trajectoryID = strings.TrimSpace(step.Metadata.SourceTrajectoryStepInfo.TrajectoryID)
			break
		}
	}

	turns := make([]ThreadTurnDTO, 0, 8)
	approvals := make([]PendingApprovalDTO, 0, 2)
	var currentTurn *ThreadTurnDTO

	ensureTurn := func(createdAt string) *ThreadTurnDTO {
		if currentTurn != nil {
			return currentTurn
		}
		idx := len(turns)
		turns = append(turns, ThreadTurnDTO{
			ID:        fmt.Sprintf("turn-%d", idx+1),
			Index:     idx,
			Status:    "completed",
			CreatedAt: createdAt,
			Items:     []ThreadItemDTO{},
		})
		currentTurn = &turns[len(turns)-1]
		return currentTurn
	}

	for idx, step := range steps {
		stepIdx := idx
		if step.Metadata.SourceTrajectoryStepInfo != nil && step.Metadata.SourceTrajectoryStepInfo.StepIndex > 0 {
			stepIdx = step.Metadata.SourceTrajectoryStepInfo.StepIndex
		}
		stepStatus := NormalizeStepStatus(step.Status)
		createdAt := strings.TrimSpace(step.Metadata.CreatedAt)

		if step.Type == "CORTEX_STEP_TYPE_USER_INPUT" {
			turnIdx := len(turns)
			turns = append(turns, ThreadTurnDTO{
				ID:        fmt.Sprintf("turn-%d", turnIdx+1),
				Index:     turnIdx,
				Status:    "completed",
				CreatedAt: createdAt,
				Items:     []ThreadItemDTO{},
			})
			currentTurn = &turns[len(turns)-1]
		}

		items := ConvertSingleStep(step, stepIdx)
		if len(items) > 0 {
			turn := ensureTurn(createdAt)
			turn.Items = append(turn.Items, items...)
			if model := extractStepModel(step); model != "" {
				turn.Model = model
			}
			updateTurnStatus(turn, stepStatus)
		} else if currentTurn != nil && (stepStatus == "running" || stepStatus == "waiting") {
			updateTurnStatus(currentTurn, stepStatus)
		}

		if stepStatus == "waiting" {
			if approval, ok := ExtractPendingApproval(step, stepIdx, trajectoryID); ok {
				approvals = append(approvals, approval)
				if currentTurn != nil {
					currentTurn.Status = "waiting"
				}
			}
		}
	}

	return turns, approvals, trajectoryID
}

func ConvertSingleStep(step daemon.TrajectoryStep, stepIdx int) []ThreadItemDTO {
	stepStatus := NormalizeStepStatus(step.Status)
	createdAt := strings.TrimSpace(step.Metadata.CreatedAt)
	model := extractStepModel(step)

	switch step.Type {
	case "CORTEX_STEP_TYPE_USER_INPUT":
		text := extractUserInputText(step.UserInput)
		if text == "" {
			return nil
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-user", stepIdx),
			StepIndex: stepIdx,
			Kind:      "user_message",
			Status:    stepStatus,
			Text:      text,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_PLANNER_RESPONSE":
		if step.PlannerResponse == nil {
			return nil
		}
		items := make([]ThreadItemDTO, 0, 2)
		thinking := strings.TrimSpace(step.PlannerResponse.Thinking)
		if thinking != "" {
			items = append(items, ThreadItemDTO{
				ID:        fmt.Sprintf("step-%d-thinking", stepIdx),
				StepIndex: stepIdx,
				Kind:      "reasoning",
				Status:    stepStatus,
				Title:     "Reasoning",
				Summary:   firstLinePreview(thinking, 120),
				Text:      thinking,
				Model:     model,
				CreatedAt: createdAt,
			})
		}
		responseText := strings.TrimSpace(step.PlannerResponse.ModifiedResponse)
		if responseText == "" {
			responseText = strings.TrimSpace(step.PlannerResponse.Response)
		}
		if responseText != "" {
			items = append(items, ThreadItemDTO{
				ID:        fmt.Sprintf("step-%d-assistant", stepIdx),
				StepIndex: stepIdx,
				Kind:      "assistant_message",
				Status:    stepStatus,
				Text:      responseText,
				Model:     model,
				CreatedAt: createdAt,
			})
		} else if len(step.PlannerResponse.ToolCalls) > 0 && thinking == "" {
			names := make([]string, 0, len(step.PlannerResponse.ToolCalls))
			for _, tc := range step.PlannerResponse.ToolCalls {
				if name := strings.TrimSpace(tc.Name); name != "" {
					names = append(names, name)
				}
			}
			if len(names) > 0 {
				items = append(items, ThreadItemDTO{
					ID:        fmt.Sprintf("step-%d-plan-tools", stepIdx),
					StepIndex: stepIdx,
					Kind:      "tool",
					Status:    stepStatus,
					Title:     "Planned tools",
					Summary:   strings.Join(names, ", "),
					Model:     model,
					CreatedAt: createdAt,
				})
			}
		}
		return items

	case "CORTEX_STEP_TYPE_RUN_COMMAND":
		if step.RunCommand == nil {
			return nil
		}
		cmd := strings.TrimSpace(step.RunCommand.CommandLine)
		if cmd == "" {
			cmd = strings.TrimSpace(step.RunCommand.ProposedCommandLine)
		}
		output := ""
		if step.RunCommand.CombinedOutput != nil {
			output = step.RunCommand.CombinedOutput.Full
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-cmd", stepIdx),
			StepIndex: stepIdx,
			Kind:      "command",
			Status:    stepStatus,
			Title:     firstLinePreview(cmd, 80),
			Command:   cmd,
			CWD:       strings.TrimSpace(step.RunCommand.CWD),
			ExitCode:  step.RunCommand.ExitCode,
			Output:    output,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_VIEW_FILE":
		if step.ViewFile == nil {
			return nil
		}
		filePath := discovery.FileURIToPath(step.ViewFile.AbsolutePathURI)
		summary := ""
		if step.ViewFile.StartLine > 0 && step.ViewFile.EndLine >= step.ViewFile.StartLine {
			summary = fmt.Sprintf("L%d-L%d", step.ViewFile.StartLine, step.ViewFile.EndLine)
		} else if step.ViewFile.NumLines > 0 {
			summary = fmt.Sprintf("%d lines", step.ViewFile.NumLines)
		}
		title := filepath.Base(filePath)
		if title == "" || title == "." {
			title = "View file"
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-view", stepIdx),
			StepIndex: stepIdx,
			Kind:      "file_view",
			Status:    stepStatus,
			Title:     title,
			FilePath:  filePath,
			Summary:   summary,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_CODE_ACTION":
		if step.CodeAction == nil {
			return nil
		}
		filePath, summary, diffText, additions, deletions := extractCodeAction(step.CodeAction)
		title := filepath.Base(filePath)
		if title == "" || title == "." {
			title = "Code edit"
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-edit", stepIdx),
			StepIndex: stepIdx,
			Kind:      "code_edit",
			Status:    stepStatus,
			Title:     title,
			FilePath:  filePath,
			Summary:   summary,
			Diff:      diffText,
			Additions: additions,
			Deletions: deletions,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_SEARCH_WEB":
		if step.SearchWeb == nil {
			return nil
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-web", stepIdx),
			StepIndex: stepIdx,
			Kind:      "web_search",
			Status:    stepStatus,
			Title:     firstLinePreview(step.SearchWeb.Query, 80),
			Query:     strings.TrimSpace(step.SearchWeb.Query),
			Summary:   strings.TrimSpace(step.SearchWeb.Summary),
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_ASK_QUESTION":
		if step.AskQuestion == nil || len(step.AskQuestion.Questions) == 0 {
			return nil
		}
		lines := make([]string, 0, len(step.AskQuestion.Questions))
		for _, q := range step.AskQuestion.Questions {
			if text := strings.TrimSpace(q.Question); text != "" {
				lines = append(lines, text)
			}
		}
		joined := strings.Join(lines, "\n")
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-question", stepIdx),
			StepIndex: stepIdx,
			Kind:      "question",
			Status:    stepStatus,
			Title:     firstLinePreview(joined, 80),
			Text:      joined,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_INVOKE_SUBAGENT":
		if step.InvokeSubagent == nil {
			return nil
		}
		parts := make([]string, 0, len(step.InvokeSubagent.Subagents))
		for _, sub := range step.InvokeSubagent.Subagents {
			label := strings.TrimSpace(sub.Role)
			if label == "" {
				label = strings.TrimSpace(sub.TypeName)
			}
			if prompt := firstLinePreview(sub.InitialPrompt, 90); prompt != "" {
				if label != "" {
					parts = append(parts, label+": "+prompt)
				} else {
					parts = append(parts, prompt)
				}
			} else if label != "" {
				parts = append(parts, label)
			}
		}
		summary := strings.Join(parts, "; ")
		if summary == "" {
			summary = fmt.Sprintf("Invoked %d subagent(s)", max(1, len(step.InvokeSubagent.Subagents)))
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-subagent", stepIdx),
			StepIndex: stepIdx,
			Kind:      "subagent",
			Status:    stepStatus,
			Title:     "Subagent",
			Summary:   summary,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_ERROR_MESSAGE":
		errText := extractStepError(step.ErrorMessage)
		if errText == "" {
			return nil
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-error", stepIdx),
			StepIndex: stepIdx,
			Kind:      "error",
			Status:    "error",
			Title:     "Error",
			Text:      errText,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_GENERIC":
		title := ""
		output := ""
		if step.Generic != nil && step.Generic.Result != nil {
			if step.Generic.Result.StepRenderInfo != nil {
				if step.Generic.Result.StepRenderInfo.Hidden && strings.TrimSpace(step.Generic.Result.Output) == "" {
					return nil
				}
				title = strings.TrimSpace(step.Generic.Result.StepRenderInfo.Title)
			}
			output = strings.TrimSpace(step.Generic.Result.Output)
		}
		if title == "" && step.Metadata.ToolCall != nil {
			title = strings.TrimSpace(step.Metadata.ToolCall.Name)
		}
		if title == "" && output == "" {
			return nil
		}
		if title == "" {
			title = "Tool step"
		}
		return []ThreadItemDTO{{
			ID:        fmt.Sprintf("step-%d-tool", stepIdx),
			StepIndex: stepIdx,
			Kind:      "tool",
			Status:    stepStatus,
			Title:     title,
			Summary:   firstLinePreview(output, 120),
			Output:    output,
			CreatedAt: createdAt,
		}}

	case "CORTEX_STEP_TYPE_CHECKPOINT",
		"CORTEX_STEP_TYPE_EPHEMERAL_MESSAGE",
		"CORTEX_STEP_TYPE_CONVERSATION_HISTORY",
		"CORTEX_STEP_TYPE_TASK_BOUNDARY":
		return nil

	default:
		if step.Metadata.ToolCall != nil && strings.TrimSpace(step.Metadata.ToolCall.Name) != "" {
			var parsedArgs any
			if rawArgs := strings.TrimSpace(step.Metadata.ToolCall.ArgumentsJSON); rawArgs != "" {
				_ = json.Unmarshal([]byte(rawArgs), &parsedArgs)
			}
			return []ThreadItemDTO{{
				ID:        fmt.Sprintf("step-%d-tool", stepIdx),
				StepIndex: stepIdx,
				Kind:      "tool",
				Status:    stepStatus,
				Title:     strings.TrimSpace(step.Metadata.ToolCall.Name),
				Arguments: parsedArgs,
				CreatedAt: createdAt,
			}}
		}
		return nil
	}
}

func ExtractPendingApproval(step daemon.TrajectoryStep, stepIndex int, fallbackTrajectoryID string) (PendingApprovalDTO, bool) {
	trajID := strings.TrimSpace(fallbackTrajectoryID)
	idx := stepIndex
	if step.Metadata.SourceTrajectoryStepInfo != nil {
		if id := strings.TrimSpace(step.Metadata.SourceTrajectoryStepInfo.TrajectoryID); id != "" {
			trajID = id
		}
		if step.Metadata.SourceTrajectoryStepInfo.StepIndex > 0 {
			idx = step.Metadata.SourceTrajectoryStepInfo.StepIndex
		}
	}

	kind, payload := detectInteractionKind(step)
	if kind == "" {
		return PendingApprovalDTO{}, false
	}

	approval := PendingApprovalDTO{
		ApprovalID:       EncodeApprovalID(kind, trajID, idx),
		Kind:             kind,
		Supported:        true,
		TrajectoryID:     trajID,
		StepIndex:        idx,
		AllowedDecisions: []string{"allow", "decline"},
		CreatedAt:        strings.TrimSpace(step.Metadata.CreatedAt),
	}

	switch kind {
	case "run_command":
		approval.Title = "Approve command execution"
		if step.RunCommand != nil {
			approval.Command = strings.TrimSpace(step.RunCommand.ProposedCommandLine)
			if approval.Command == "" {
				approval.Command = strings.TrimSpace(step.RunCommand.CommandLine)
			}
			approval.CWD = strings.TrimSpace(step.RunCommand.CWD)
		}
		if approval.Command == "" && len(payload) > 0 {
			var body struct {
				ProposedCommandLine string `json:"proposedCommandLine"`
				CommandLine         string `json:"commandLine"`
				CWD                 string `json:"cwd"`
			}
			if json.Unmarshal(payload, &body) == nil {
				approval.Command = strings.TrimSpace(body.ProposedCommandLine)
				if approval.Command == "" {
					approval.Command = strings.TrimSpace(body.CommandLine)
				}
				if approval.CWD == "" {
					approval.CWD = strings.TrimSpace(body.CWD)
				}
			}
		}
		approval.Summary = approval.Command
		approval.AllowedDecisions = []string{"allow", "decline"}

	case "file_permission":
		approval.Title = "Approve file access"
		approval.AllowedDecisions = []string{"allow", "allow_conversation", "allow_workspace", "decline"}
		var body struct {
			AbsolutePathURI string `json:"absolutePathUri"`
			Path            string `json:"path"`
			Reason          string `json:"reason"`
			Description     string `json:"description"`
		}
		if len(payload) > 0 && json.Unmarshal(payload, &body) == nil {
			approval.AbsolutePathURI = strings.TrimSpace(body.AbsolutePathURI)
			if approval.AbsolutePathURI != "" {
				approval.FilePath = discovery.FileURIToPath(approval.AbsolutePathURI)
			} else if body.Path != "" {
				approval.FilePath = discovery.NormalizeWorkspacePath(body.Path)
				approval.AbsolutePathURI = discovery.PathToFileURI(approval.FilePath)
			}
			approval.Summary = firstNonEmpty(body.Reason, body.Description, approval.FilePath)
		}
		if approval.FilePath == "" && step.ViewFile != nil {
			approval.AbsolutePathURI = strings.TrimSpace(step.ViewFile.AbsolutePathURI)
			approval.FilePath = discovery.FileURIToPath(approval.AbsolutePathURI)
		}
		if approval.FilePath == "" && step.CodeAction != nil {
			filePath, summary, diffText, _, _ := extractCodeAction(step.CodeAction)
			approval.FilePath = filePath
			approval.AbsolutePathURI = discovery.PathToFileURI(filePath)
			approval.Summary = firstNonEmpty(approval.Summary, summary)
			approval.Diff = diffText
		}

	case "permission":
		approval.Title = "Permission requested"
		approval.AllowedDecisions = []string{"allow", "allow_conversation", "allow_workspace", "decline"}
		var body struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Reason      string `json:"reason"`
			ToolName    string `json:"toolName"`
		}
		if len(payload) > 0 && json.Unmarshal(payload, &body) == nil {
			if body.Title != "" {
				approval.Title = strings.TrimSpace(body.Title)
			}
			approval.Summary = firstNonEmpty(body.Description, body.Reason, body.ToolName)
		}

	case "approval":
		approval.Title = "Approval requested"
		approval.AllowedDecisions = []string{"allow", "decline"}
		var body struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Prompt      string `json:"prompt"`
			Summary     string `json:"summary"`
		}
		if len(payload) > 0 && json.Unmarshal(payload, &body) == nil {
			if body.Title != "" {
				approval.Title = strings.TrimSpace(body.Title)
			}
			approval.Summary = firstNonEmpty(body.Description, body.Prompt, body.Summary)
		}

	case "mcp":
		approval.Title = "Approve MCP tool invocation"
		approval.AllowedDecisions = []string{"allow", "decline"}
		var body struct {
			ServerName string `json:"serverName"`
			ToolName   string `json:"toolName"`
			Summary    string `json:"summary"`
		}
		if len(payload) > 0 && json.Unmarshal(payload, &body) == nil {
			if body.ToolName != "" && body.ServerName != "" {
				approval.Summary = body.ServerName + " / " + body.ToolName
			} else {
				approval.Summary = firstNonEmpty(body.Summary, body.ToolName, body.ServerName)
			}
		}
		if approval.Summary == "" && step.Metadata.ToolCall != nil {
			approval.Summary = strings.TrimSpace(step.Metadata.ToolCall.Name)
		}

	case "ask_question":
		approval.Title = "Question from Antigravity"
		approval.AllowedDecisions = []string{"submit", "cancel"}
		questions := extractApprovalQuestions(step, payload)
		approval.Questions = questions
		if len(questions) > 0 {
			approval.Summary = questions[0].Question
		}

	case "browser_setup":
		approval.Title = "Browser setup required"
		approval.Supported = false
		approval.UnsupportedReason = "Browser setup interactions require completing setup inside the native Antigravity App."
		approval.AllowedDecisions = []string{}
		approval.Summary = approval.UnsupportedReason

	default:
		approval.Title = "Interactive action required"
		approval.Supported = false
		approval.UnsupportedReason = "This Antigravity interaction type is not supported remotely; please respond in the Antigravity App."
		approval.AllowedDecisions = []string{}
		approval.Summary = approval.UnsupportedReason
	}

	return approval, true
}

func ExtractStreamWaitingApprovals(waiting []daemon.StreamWaitingStep, fallbackTrajectoryID string) []PendingApprovalDTO {
	out := make([]PendingApprovalDTO, 0, len(waiting))
	for _, entry := range waiting {
		var step daemon.TrajectoryStep
		if entry.Step != nil {
			step = *entry.Step
		}
		if len(entry.RequestedInteraction) > 0 && len(step.RequestedInteraction) == 0 {
			step.RequestedInteraction = entry.RequestedInteraction
		}
		if step.Status == "" {
			step.Status = "CORTEX_STEP_STATUS_WAITING"
		}
		trajID := firstNonEmpty(entry.TrajectoryID, fallbackTrajectoryID)
		if approval, ok := ExtractPendingApproval(step, entry.StepIndex, trajID); ok {
			out = append(out, approval)
		}
	}
	return out
}

func detectInteractionKind(step daemon.TrajectoryStep) (string, json.RawMessage) {
	if len(step.RequestedInteraction) > 0 {
		rawKeys := make([]string, 0, len(step.RequestedInteraction))
		for rawKey := range step.RequestedInteraction {
			rawKeys = append(rawKeys, rawKey)
		}
		sort.Strings(rawKeys)

		normalizedMap := make(map[string]json.RawMessage, len(rawKeys))
		orderedNormalized := make([]string, 0, len(rawKeys))
		for _, rawKey := range rawKeys {
			rawPayload := step.RequestedInteraction[rawKey]
			if isEmptyJSONValue(rawPayload) {
				continue
			}
			normalized := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(rawKey), "_", ""))
			if _, exists := normalizedMap[normalized]; !exists {
				normalizedMap[normalized] = rawPayload
				orderedNormalized = append(orderedNormalized, normalized)
			}
		}

		knownPriority := []struct {
			key  string
			kind string
		}{
			{"runcommand", "run_command"},
			{"filepermission", "file_permission"},
			{"permission", "permission"},
			{"approvalinteraction", "approval"},
			{"approval", "approval"},
			{"askquestion", "ask_question"},
			{"mcp", "mcp"},
		}
		for _, candidate := range knownPriority {
			if payload, ok := normalizedMap[candidate.key]; ok {
				return candidate.kind, payload
			}
		}
		for _, normalized := range orderedNormalized {
			if strings.Contains(normalized, "browser") {
				return "browser_setup", normalizedMap[normalized]
			}
		}
		if len(orderedNormalized) > 0 {
			return "unknown", normalizedMap[orderedNormalized[0]]
		}
	}
	if NormalizeStepStatus(step.Status) != "waiting" {
		return "", nil
	}
	switch step.Type {
	case "CORTEX_STEP_TYPE_RUN_COMMAND":
		return "run_command", nil
	case "CORTEX_STEP_TYPE_ASK_QUESTION":
		return "ask_question", nil
	default:
		return "approval", nil
	}
}

func extractApprovalQuestions(step daemon.TrajectoryStep, payload json.RawMessage) []ApprovalQuestionDTO {
	var source []daemon.AskQuestionItem
	if step.AskQuestion != nil && len(step.AskQuestion.Questions) > 0 {
		source = step.AskQuestion.Questions
	} else if len(payload) > 0 {
		var body struct {
			Questions []daemon.AskQuestionItem `json:"questions"`
		}
		if json.Unmarshal(payload, &body) == nil {
			source = body.Questions
		}
	}
	result := make([]ApprovalQuestionDTO, 0, len(source))
	for idx, q := range source {
		qid := strings.TrimSpace(q.ID)
		if qid == "" {
			qid = fmt.Sprintf("q-%d", idx+1)
		}
		opts := make([]ApprovalQuestionOptionDTO, 0, len(q.Options))
		for optIdx, opt := range q.Options {
			oid := strings.TrimSpace(opt.ID)
			label := firstNonEmpty(opt.Label, opt.Text, oid)
			if oid == "" {
				oid = fmt.Sprintf("opt-%d", optIdx+1)
			}
			opts = append(opts, ApprovalQuestionOptionDTO{
				ID:          oid,
				Label:       label,
				Description: strings.TrimSpace(opt.Description),
			})
		}
		result = append(result, ApprovalQuestionDTO{
			ID:            qid,
			Header:        strings.TrimSpace(q.Header),
			Question:      strings.TrimSpace(q.Question),
			IsMultiSelect: q.IsMultiSelect,
			Options:       opts,
		})
	}
	return result
}

func ConvertTranscriptEntries(entries []sessions.TranscriptEntry) []ThreadTurnDTO {
	turns := make([]ThreadTurnDTO, 0, 8)
	var currentTurn *ThreadTurnDTO

	ensureTurn := func(createdAt string) *ThreadTurnDTO {
		if currentTurn != nil {
			return currentTurn
		}
		idx := len(turns)
		turns = append(turns, ThreadTurnDTO{
			ID:        fmt.Sprintf("turn-%d", idx+1),
			Index:     idx,
			Status:    "completed",
			CreatedAt: createdAt,
			Items:     []ThreadItemDTO{},
		})
		currentTurn = &turns[len(turns)-1]
		return currentTurn
	}

	for idx, entry := range entries {
		stepIdx := entry.StepIndex
		if stepIdx == 0 && idx > 0 {
			stepIdx = idx
		}
		kindKey := strings.ToUpper(strings.TrimSpace(entry.Type))
		createdAt := strings.TrimSpace(entry.CreatedAt)

		switch kindKey {
		case "USER_INPUT", "CORTEX_STEP_TYPE_USER_INPUT":
			text := firstNonEmpty(entry.Text, entry.Response, sessions.ExtractEntryText(entry.Content))
			if text == "" {
				continue
			}
			turnIdx := len(turns)
			turns = append(turns, ThreadTurnDTO{
				ID:        fmt.Sprintf("turn-%d", turnIdx+1),
				Index:     turnIdx,
				Status:    "completed",
				CreatedAt: createdAt,
				Items: []ThreadItemDTO{{
					ID:        fmt.Sprintf("transcript-%d-user", stepIdx),
					StepIndex: stepIdx,
					Kind:      "user_message",
					Status:    "completed",
					Text:      text,
					CreatedAt: createdAt,
				}},
			})
			currentTurn = &turns[len(turns)-1]

		case "PLANNER_RESPONSE", "CORTEX_STEP_TYPE_PLANNER_RESPONSE":
			turn := ensureTurn(createdAt)
			if entry.Model != "" {
				turn.Model = entry.Model
			}
			if thinking := strings.TrimSpace(entry.Thinking); thinking != "" {
				turn.Items = append(turn.Items, ThreadItemDTO{
					ID:        fmt.Sprintf("transcript-%d-thinking", stepIdx),
					StepIndex: stepIdx,
					Kind:      "reasoning",
					Status:    "completed",
					Title:     "Reasoning",
					Summary:   firstLinePreview(thinking, 120),
					Text:      thinking,
					Model:     entry.Model,
					CreatedAt: createdAt,
				})
			}
			text := firstNonEmpty(entry.Response, entry.Text, sessions.ExtractEntryText(entry.Content))
			if text != "" {
				turn.Items = append(turn.Items, ThreadItemDTO{
					ID:        fmt.Sprintf("transcript-%d-assistant", stepIdx),
					StepIndex: stepIdx,
					Kind:      "assistant_message",
					Status:    "completed",
					Text:      text,
					Model:     entry.Model,
					CreatedAt: createdAt,
				})
			}

		case "ERROR_MESSAGE", "CORTEX_STEP_TYPE_ERROR_MESSAGE":
			text := firstNonEmpty(sessions.ExtractEntryText(entry.Error), entry.Text, sessions.ExtractEntryText(entry.Content))
			if text == "" {
				continue
			}
			turn := ensureTurn(createdAt)
			turn.Status = "error"
			turn.Items = append(turn.Items, ThreadItemDTO{
				ID:        fmt.Sprintf("transcript-%d-error", stepIdx),
				StepIndex: stepIdx,
				Kind:      "error",
				Status:    "error",
				Title:     "Error",
				Text:      text,
				CreatedAt: createdAt,
			})

		case "GENERIC", "CORTEX_STEP_TYPE_GENERIC":
			text := firstNonEmpty(entry.Text, sessions.ExtractEntryText(entry.Content))
			if text == "" {
				continue
			}
			turn := ensureTurn(createdAt)
			turn.Items = append(turn.Items, ThreadItemDTO{
				ID:        fmt.Sprintf("transcript-%d-tool", stepIdx),
				StepIndex: stepIdx,
				Kind:      "tool",
				Status:    "completed",
				Title:     "Tool step",
				Summary:   firstLinePreview(text, 120),
				Output:    text,
				CreatedAt: createdAt,
			})

		case "SYSTEM_MESSAGE":
			text := firstNonEmpty(entry.Text, sessions.ExtractEntryText(entry.Content))
			if text == "" {
				continue
			}
			turn := ensureTurn(createdAt)
			turn.Items = append(turn.Items, ThreadItemDTO{
				ID:        fmt.Sprintf("transcript-%d-sys", stepIdx),
				StepIndex: stepIdx,
				Kind:      "system",
				Status:    "completed",
				Title:     "System",
				Text:      text,
				CreatedAt: createdAt,
			})

		case "CHECKPOINT":
			continue
		}
	}
	return turns
}

func extractUserInputText(input *daemon.StepUserInput) string {
	if input == nil || len(input.Items) == 0 {
		return ""
	}
	parts := make([]string, 0, len(input.Items))
	for _, part := range input.Items {
		if trimmed := strings.TrimSpace(part.Text); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, "\n")
}

func extractStepModel(step daemon.TrajectoryStep) string {
	if step.Metadata.ModelUsage != nil && strings.TrimSpace(step.Metadata.ModelUsage.Model) != "" {
		return strings.TrimSpace(step.Metadata.ModelUsage.Model)
	}
	return strings.TrimSpace(step.Metadata.GeneratorModel)
}

func extractCodeAction(action *daemon.StepCodeAction) (filePath string, summary string, diffText string, additions int, deletions int) {
	if action.ActionResult != nil && action.ActionResult.Edit != nil {
		if uri := strings.TrimSpace(action.ActionResult.Edit.AbsoluteURI); uri != "" {
			filePath = discovery.FileURIToPath(uri)
		}
		if action.ActionResult.Edit.Diff != nil && action.ActionResult.Edit.Diff.UnifiedDiff != nil {
			lines := action.ActionResult.Edit.Diff.UnifiedDiff.Lines
			formatted := make([]string, 0, len(lines))
			for _, line := range lines {
				prefix := ""
				upperType := strings.ToUpper(line.Type)
				switch {
				case strings.Contains(upperType, "ADD") && !strings.HasPrefix(line.Text, "+"):
					prefix = "+"
				case (strings.Contains(upperType, "DEL") || strings.Contains(upperType, "REM")) && !strings.HasPrefix(line.Text, "-"):
					prefix = "-"
				}
				formatted = append(formatted, prefix+line.Text)
			}
			diffText = strings.Join(formatted, "\n")
		}
	}
	if action.ActionSpec != nil && action.ActionSpec.Command != nil {
		summary = strings.TrimSpace(action.ActionSpec.Command.Instruction)
		if filePath == "" && action.ActionSpec.Command.File != nil {
			if uri := strings.TrimSpace(action.ActionSpec.Command.File.AbsoluteURI); uri != "" {
				filePath = discovery.FileURIToPath(uri)
			} else if p := strings.TrimSpace(action.ActionSpec.Command.File.Path); p != "" {
				filePath = discovery.NormalizeWorkspacePath(p)
			}
		}
	}
	if action.DiffStats != nil {
		additions = action.DiffStats.Additions
		deletions = action.DiffStats.Deletions
	}
	return filePath, summary, diffText, additions, deletions
}

func extractStepError(errStep *daemon.StepErrorMessage) string {
	if errStep == nil || errStep.Error == nil {
		return ""
	}
	return firstNonEmpty(
		errStep.Error.UserErrorMessage,
		errStep.Error.ShortError,
		errStep.Error.Message,
		errStep.Error.FullError,
	)
}

func updateTurnStatus(turn *ThreadTurnDTO, stepStatus string) {
	switch stepStatus {
	case "waiting":
		turn.Status = "waiting"
	case "running":
		if turn.Status != "waiting" {
			turn.Status = "running"
		}
	case "error":
		if turn.Status != "running" && turn.Status != "waiting" {
			turn.Status = "error"
		}
	case "cancelled":
		if turn.Status != "running" && turn.Status != "waiting" {
			turn.Status = "cancelled"
		}
	}
}

func firstLinePreview(raw string, maxLen int) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if nl := strings.IndexAny(trimmed, "\r\n"); nl >= 0 {
		trimmed = strings.TrimSpace(trimmed[:nl])
	}
	if maxLen > 0 && len(trimmed) > maxLen {
		return shrinkText(trimmed, maxLen)
	}
	return trimmed
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func isEmptyJSONValue(raw json.RawMessage) bool {
	trimmed := strings.TrimSpace(string(raw))
	return trimmed == "" || trimmed == "null"
}
