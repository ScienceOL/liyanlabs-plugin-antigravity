package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/sessions"
)

func (svc *Service) handleThreadStart(ctx context.Context, rawArgs json.RawMessage, callCtx CallContext) (TurnStartResultDTO, error) {
	var params struct {
		HomeID    string   `json:"homeId"`
		CWD       string   `json:"cwd"`
		ProjectID string   `json:"projectId"`
		Title     string   `json:"title"`
		Prompt    string   `json:"prompt"`
		Model     string   `json:"model"`
		Tags      []string `json:"tags"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return TurnStartResultDTO{}, err
	}
	prompt := strings.TrimSpace(params.Prompt)
	if prompt == "" {
		return TurnStartResultDTO{}, errors.New("prompt is required")
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	client, endpoint, running := svc.daemonClient(ctx, home)
	if !running {
		return TurnStartResultDTO{}, errors.New("Antigravity daemon is not running on this device; open Antigravity App to start a conversation")
	}

	workspacePath := strings.TrimSpace(params.CWD)
	var workspaceURIs []string
	cfg := discovery.LoadConfig(home.ConfigDir)
	if workspacePath == "" && strings.TrimSpace(params.ProjectID) != "" {
		for _, proj := range cfg.Projects {
			if proj.ID == strings.TrimSpace(params.ProjectID) {
				if proj.FolderURI != "" {
					workspaceURIs = append(workspaceURIs, proj.FolderURI)
				}
				workspacePath = proj.WorkspacePath
				break
			}
		}
	}
	if workspacePath == "" && callCtx.WorkspaceWorkdir != "" {
		workspacePath = callCtx.WorkspaceWorkdir
	}
	if len(workspaceURIs) == 0 && workspacePath != "" {
		workspaceURIs = append(workspaceURIs, discovery.PathToFileURI(workspacePath))
	}

	var requestedModel *daemon.ModelOrAlias
	modelName := strings.TrimSpace(params.Model)
	if modelName != "" {
		requestedModel = &daemon.ModelOrAlias{Model: modelName}
	}

	startResp, startErr := client.StartCascade(ctx, daemon.StartCascadeRequest{
		Source:         "CORTEX_TRAJECTORY_SOURCE_CASCADE_CLIENT",
		TrajectoryType: "CORTEX_TRAJECTORY_TYPE_CASCADE",
		WorkspaceURIs:  workspaceURIs,
		RequestedModel: requestedModel,
	})
	var cascadeID string
	if startErr == nil && strings.TrimSpace(startResp.CascadeID) != "" {
		cascadeID = strings.TrimSpace(startResp.CascadeID)
		if strings.TrimSpace(params.Title) != "" || len(params.Tags) > 0 {
			_, _ = client.UpdateConversation(ctx, daemon.UpdateConversationRequest{
				ConversationID: cascadeID,
				Annotations: daemon.ConversationAnnotations{
					Title: strings.TrimSpace(params.Title),
					Tags:  params.Tags,
				},
			})
		}
		sendErr := client.SendUserCascadeMessage(ctx, buildSendMessageRequest(cascadeID, prompt, modelName, endpoint.LSVersion))
		if sendErr != nil {
			return TurnStartResultDTO{}, sendErr
		}
	} else {
		// Fallback to ConversationService/CreateConversation if StartCascade is unavailable.
		createResp, createErr := client.CreateConversation(ctx, daemon.CreateConversationRequest{
			ProjectID: strings.TrimSpace(params.ProjectID),
			Title:     strings.TrimSpace(params.Title),
			Tags:      params.Tags,
			Model:     modelName,
			Prompt:    []daemon.PromptPart{{Text: prompt}},
		})
		if createErr != nil {
			if startErr != nil {
				return TurnStartResultDTO{}, startErr
			}
			return TurnStartResultDTO{}, createErr
		}
		cascadeID = strings.TrimSpace(createResp.Conversation.ID)
		if cascadeID == "" {
			return TurnStartResultDTO{}, errors.New("Antigravity daemon did not return a conversation ID")
		}
	}

	if err := sessions.ValidateConversationID(cascadeID); err != nil {
		return TurnStartResultDTO{}, fmt.Errorf("Antigravity daemon returned an invalid conversation ID: %w", err)
	}

	svc.streamHub.Ensure(client, home.HomeID, cascadeID)
	var cursor int64
	if snap, ok := svc.streamHub.Peek(home.HomeID, cascadeID); ok {
		cursor = snap.Cursor
	}

	title := strings.TrimSpace(params.Title)
	if title == "" {
		title = firstLinePreview(prompt, 80)
	}
	return TurnStartResultDTO{
		HomeID:    home.HomeID,
		ThreadID:  cascadeID,
		Title:     title,
		ProjectID: strings.TrimSpace(params.ProjectID),
		Workspace: workspacePath,
		Model:     modelName,
		RunState:  "running",
		Accepted:  true,
		Cursor:    cursor,
	}, nil
}

func (svc *Service) handleTurnSend(ctx context.Context, rawArgs json.RawMessage) (TurnStartResultDTO, error) {
	var params struct {
		HomeID   string `json:"homeId"`
		ThreadID string `json:"threadId"`
		Prompt   string `json:"prompt"`
		Model    string `json:"model"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return TurnStartResultDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	prompt := strings.TrimSpace(params.Prompt)
	if prompt == "" {
		return TurnStartResultDTO{}, errors.New("prompt is required")
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return TurnStartResultDTO{}, err
	}
	client, endpoint, running := svc.daemonClient(ctx, home)
	if !running {
		return TurnStartResultDTO{}, errors.New("Antigravity daemon is not running on this device; open Antigravity App to send messages")
	}
	modelName := strings.TrimSpace(params.Model)
	if err := client.SendUserCascadeMessage(ctx, buildSendMessageRequest(threadID, prompt, modelName, endpoint.LSVersion)); err != nil {
		return TurnStartResultDTO{}, err
	}
	svc.streamHub.Ensure(client, home.HomeID, threadID)
	svc.readCache.invalidate(home.HomeID, threadID)
	svc.streamHub.ResetStatusForNewTurn(home.HomeID, threadID)
	var cursor int64
	if snap, ok := svc.streamHub.Peek(home.HomeID, threadID); ok {
		cursor = snap.Cursor
	}
	return TurnStartResultDTO{
		HomeID:   home.HomeID,
		ThreadID: threadID,
		Model:    modelName,
		RunState: "running",
		Accepted: true,
		Cursor:   cursor,
	}, nil
}

func (svc *Service) handleTurnCancel(ctx context.Context, rawArgs json.RawMessage) (TurnCancelResultDTO, error) {
	var params struct {
		HomeID              string `json:"homeId"`
		ThreadID            string `json:"threadId"`
		KillBackgroundTasks bool   `json:"killBackgroundTasks"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return TurnCancelResultDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return TurnCancelResultDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return TurnCancelResultDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	if !running {
		return TurnCancelResultDTO{}, errors.New("Antigravity daemon is not running on this device")
	}
	if err := client.CancelCascadeInvocation(ctx, daemon.CancelCascadeInvocationRequest{
		CascadeID:           threadID,
		KillBackgroundTasks: params.KillBackgroundTasks,
		NotifyParent:        false,
	}); err != nil {
		return TurnCancelResultDTO{}, err
	}
	svc.readCache.invalidate(home.HomeID, threadID)
	return TurnCancelResultDTO{
		HomeID:    home.HomeID,
		ThreadID:  threadID,
		Cancelled: true,
		RunState:  "cancelling",
	}, nil
}

func (svc *Service) handleApprovalRespond(ctx context.Context, rawArgs json.RawMessage) (ApprovalRespondResultDTO, error) {
	var params struct {
		HomeID      string         `json:"homeId"`
		ThreadID    string         `json:"threadId"`
		ApprovalID  string         `json:"approvalId"`
		Decision    string         `json:"decision"`
		CommandLine string         `json:"commandLine"`
		Answers     map[string]any `json:"answers"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	approvalID := strings.TrimSpace(params.ApprovalID)
	decision := strings.ToLower(strings.TrimSpace(params.Decision))
	if approvalID == "" || decision == "" {
		return ApprovalRespondResultDTO{}, errors.New("approvalId and decision are required")
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	if !running {
		return ApprovalRespondResultDTO{}, errors.New("Antigravity daemon is not running on this device")
	}

	matched, found := svc.findPendingApproval(ctx, client, home.HomeID, threadID, approvalID)
	if !found {
		return ApprovalRespondResultDTO{}, fmt.Errorf("pending approval %q not found", approvalID)
	}
	kind := matched.Kind
	trajID := matched.TrajectoryID
	stepIndex := matched.StepIndex

	if kind == "browser_setup" {
		return ApprovalRespondResultDTO{}, errors.New("browser setup interactions cannot be completed remotely; please open Antigravity App to respond")
	}
	if !matched.Supported {
		reason := matched.UnsupportedReason
		if reason == "" {
			reason = "this interaction type is not supported remotely; please open Antigravity App to respond"
		}
		return ApprovalRespondResultDTO{}, errors.New(reason)
	}
	if err := validateApprovalDecision(kind, matched.AllowedDecisions, decision); err != nil {
		return ApprovalRespondResultDTO{}, err
	}

	interaction := daemon.CascadeUserInteraction{
		TrajectoryID: trajID,
		StepIndex:    stepIndex,
	}
	scope := mapPermissionScope(decision)

	switch kind {
	case "run_command":
		proposed := matched.Command
		submitted := strings.TrimSpace(params.CommandLine)
		if submitted == "" {
			submitted = proposed
		}
		interaction.RunCommand = &daemon.RunCommandInteraction{
			Confirm:              decision == "allow",
			ProposedCommandLine:  proposed,
			SubmittedCommandLine: submitted,
		}
	case "permission":
		interaction.Permission = &daemon.PermissionInteraction{
			Allow: decision == "allow" || decision == "allow_conversation" || decision == "allow_workspace",
			Scope: scope,
		}
	case "file_permission":
		absURI := matched.AbsolutePathURI
		if absURI == "" && matched.FilePath != "" {
			absURI = discovery.PathToFileURI(matched.FilePath)
		}
		interaction.FilePermission = &daemon.FilePermissionInteraction{
			Allow:           decision == "allow" || decision == "allow_conversation" || decision == "allow_workspace",
			Scope:           scope,
			AbsolutePathURI: absURI,
		}
	case "approval":
		interaction.ApprovalInteraction = &daemon.ConfirmInteraction{
			Confirm: decision == "allow",
		}
	case "mcp":
		interaction.MCP = &daemon.ConfirmInteraction{
			Confirm: decision == "allow",
		}
	case "ask_question":
		cancelled := decision == "cancel"
		responses := buildAskQuestionResponses(matched.Questions, params.Answers, cancelled)
		interaction.AskQuestion = &daemon.AskQuestionInteraction{
			Responses: responses,
			Cancelled: cancelled,
		}
	default:
		return ApprovalRespondResultDTO{}, errors.New("unsupported Antigravity interaction type; please open Antigravity App to respond")
	}

	if err := client.HandleCascadeUserInteraction(ctx, daemon.HandleCascadeUserInteractionRequest{
		CascadeID:   threadID,
		Interaction: interaction,
	}); err != nil {
		return ApprovalRespondResultDTO{}, err
	}
	svc.readCache.invalidate(home.HomeID, threadID)
	return ApprovalRespondResultDTO{
		HomeID:     home.HomeID,
		ThreadID:   threadID,
		ApprovalID: approvalID,
		Kind:       kind,
		Decision:   decision,
		Handled:    true,
	}, nil
}

func (svc *Service) handleThreadManage(ctx context.Context, rawArgs json.RawMessage) (ThreadManageResultDTO, error) {
	var params struct {
		HomeID   string `json:"homeId"`
		ThreadID string `json:"threadId"`
		Action   string `json:"action"`
		Title    string `json:"title"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return ThreadManageResultDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return ThreadManageResultDTO{}, err
	}
	action := strings.ToLower(strings.TrimSpace(params.Action))
	if action == "" {
		return ThreadManageResultDTO{}, errors.New("action is required")
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return ThreadManageResultDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	if !running {
		return ThreadManageResultDTO{}, errors.New("Antigravity daemon is not running on this device")
	}

	var annotations daemon.ConversationAnnotations
	switch action {
	case "rename":
		title := strings.TrimSpace(params.Title)
		if title == "" {
			return ThreadManageResultDTO{}, errors.New("title is required for rename")
		}
		annotations.Title = title
	case "archive":
		flag := true
		annotations.Archived = &flag
	case "unarchive":
		flag := false
		annotations.Archived = &flag
	case "pin":
		flag := true
		annotations.Pinned = &flag
	case "unpin":
		flag := false
		annotations.Pinned = &flag
	default:
		return ThreadManageResultDTO{}, fmt.Errorf("unsupported manage action %q", action)
	}

	updatedConv, err := client.UpdateConversation(ctx, daemon.UpdateConversationRequest{
		ConversationID: threadID,
		Annotations:    annotations,
	})
	if err != nil {
		return ThreadManageResultDTO{}, err
	}
	result := ThreadManageResultDTO{
		HomeID:   home.HomeID,
		ThreadID: threadID,
		Action:   action,
		Title:    firstNonEmpty(updatedConv.Annotations.Title, annotations.Title),
		Archived: (updatedConv.Annotations.Archived != nil && *updatedConv.Annotations.Archived) || (annotations.Archived != nil && *annotations.Archived),
		Pinned:   (updatedConv.Annotations.Pinned != nil && *updatedConv.Annotations.Pinned) || (annotations.Pinned != nil && *annotations.Pinned),
		Updated:  true,
	}
	if annotations.Archived != nil && updatedConv.Annotations.Archived == nil {
		result.Archived = *annotations.Archived
	}
	if annotations.Pinned != nil && updatedConv.Annotations.Pinned == nil {
		result.Pinned = *annotations.Pinned
	}
	return result, nil
}

func (svc *Service) handleThreadDelete(ctx context.Context, rawArgs json.RawMessage) (ThreadDeleteResultDTO, error) {
	var params struct {
		HomeID   string `json:"homeId"`
		ThreadID string `json:"threadId"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return ThreadDeleteResultDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return ThreadDeleteResultDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return ThreadDeleteResultDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	if !running {
		return ThreadDeleteResultDTO{}, errors.New("Antigravity daemon is not running on this device")
	}
	svc.streamHub.Stop(home.HomeID, threadID)
	if err := client.DeleteConversation(ctx, threadID); err != nil {
		return ThreadDeleteResultDTO{}, err
	}
	svc.readCache.invalidate(home.HomeID, threadID)
	return ThreadDeleteResultDTO{
		HomeID:   home.HomeID,
		ThreadID: threadID,
		Deleted:  true,
	}, nil
}

func (svc *Service) findPendingApproval(ctx context.Context, client *daemon.Client, homeID string, threadID string, approvalID string) (PendingApprovalDTO, bool) {
	if stepsResp, err := client.GetCascadeTrajectorySteps(ctx, threadID, 0); err == nil {
		_, approvals, _ := ConvertTrajectorySteps(stepsResp.Steps, "")
		for _, cand := range approvals {
			if cand.ApprovalID == approvalID {
				return cand, true
			}
		}
		return PendingApprovalDTO{}, false
	}
	if snap, ok := svc.streamHub.Peek(homeID, threadID); ok && len(snap.WaitingSteps) > 0 {
		for _, cand := range ExtractStreamWaitingApprovals(snap.WaitingSteps, snap.TrajectoryID) {
			if cand.ApprovalID == approvalID {
				return cand, true
			}
		}
	}
	return PendingApprovalDTO{}, false
}

func validateApprovalDecision(kind string, allowed []string, decision string) error {
	var valid []string
	switch kind {
	case "run_command", "approval", "mcp":
		valid = []string{"allow", "decline"}
	case "permission", "file_permission":
		valid = []string{"allow", "allow_conversation", "allow_workspace", "decline"}
	case "ask_question":
		valid = []string{"submit", "cancel"}
	default:
		return errors.New("unsupported Antigravity interaction type; please open Antigravity App to respond")
	}
	if !slices.Contains(valid, decision) {
		return fmt.Errorf("decision %q is not allowed for %s interaction", decision, kind)
	}
	if len(allowed) > 0 && !slices.Contains(allowed, decision) {
		return fmt.Errorf("decision %q is not allowed for %s interaction", decision, kind)
	}
	return nil
}

func buildSendMessageRequest(cascadeID string, prompt string, model string, lsVersion string) daemon.SendUserCascadeMessageRequest {
	req := daemon.SendUserCascadeMessageRequest{
		Metadata: daemon.CascadeMessageMetadata{
			IDEName:    "antigravity",
			IDEVersion: lsVersion,
		},
		CascadeID:        cascadeID,
		Items:            []daemon.PromptPart{{Text: prompt}},
		MessageOrigin:    "AGENT_MESSAGE_ORIGIN_IDE",
		DeliveryStrategy: "MESSAGE_DELIVERY_STRATEGY_NEXT_INVOCATION",
		ClientMessageID:  uuid.NewString(),
	}
	if model != "" {
		req.CascadeConfig = &daemon.CascadeConfig{
			PlannerConfig: &daemon.CascadePlannerConfig{
				PlanModel:      model,
				RequestedModel: &daemon.ModelOrAlias{Model: model},
				ModelName:      model,
			},
		}
	}
	return req
}

func mapPermissionScope(decision string) string {
	switch decision {
	case "allow_conversation":
		return "PERMISSION_SCOPE_CONVERSATION"
	case "allow_workspace":
		return "PERMISSION_SCOPE_WORKSPACE"
	default:
		return "PERMISSION_SCOPE_ONCE"
	}
}

func buildAskQuestionResponses(questions []ApprovalQuestionDTO, answers map[string]any, cancelled bool) []daemon.AskQuestionResponseEntry {
	if cancelled {
		return nil
	}
	responses := make([]daemon.AskQuestionResponseEntry, 0, max(len(questions), len(answers)))
	if len(questions) > 0 {
		for _, q := range questions {
			opts := make([]daemon.AskQuestionOption, 0, len(q.Options))
			optIDs := map[string]bool{}
			for _, opt := range q.Options {
				optIDs[opt.ID] = true
				opts = append(opts, daemon.AskQuestionOption{
					ID:          opt.ID,
					Label:       opt.Label,
					Description: opt.Description,
				})
			}
			entry := daemon.AskQuestionResponseEntry{
				Question:      q.Question,
				Options:       opts,
				IsMultiSelect: q.IsMultiSelect,
			}
			rawAns, ok := lookupAnswer(answers, q.ID, q.Question)
			if !ok {
				entry.Skipped = true
			} else {
				applyAnswerToEntry(&entry, rawAns, optIDs)
			}
			responses = append(responses, entry)
		}
		return responses
	}
	for key, rawAns := range answers {
		entry := daemon.AskQuestionResponseEntry{Question: key}
		applyAnswerToEntry(&entry, rawAns, nil)
		responses = append(responses, entry)
	}
	return responses
}

func lookupAnswer(answers map[string]any, id string, question string) (any, bool) {
	if len(answers) == 0 {
		return nil, false
	}
	if val, ok := answers[id]; ok {
		return val, true
	}
	if val, ok := answers[question]; ok {
		return val, true
	}
	return nil, false
}

func applyAnswerToEntry(entry *daemon.AskQuestionResponseEntry, raw any, optionIDs map[string]bool) {
	switch typed := raw.(type) {
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			entry.Skipped = true
			return
		}
		if optionIDs != nil && optionIDs[trimmed] {
			entry.SelectedOptionIDs = []string{trimmed}
		} else {
			entry.WriteInResponse = trimmed
		}
	case []any:
		selected := make([]string, 0, len(typed))
		for _, item := range typed {
			if str, ok := item.(string); ok && strings.TrimSpace(str) != "" {
				selected = append(selected, strings.TrimSpace(str))
			}
		}
		if len(selected) == 0 {
			entry.Skipped = true
		} else {
			entry.SelectedOptionIDs = selected
		}
	case map[string]any:
		if skipped, ok := typed["skipped"].(bool); ok && skipped {
			entry.Skipped = true
			return
		}
		if writeIn, ok := typed["writeInResponse"].(string); ok {
			entry.WriteInResponse = strings.TrimSpace(writeIn)
		}
		if ids, ok := typed["selectedOptionIds"].([]any); ok {
			for _, item := range ids {
				if str, ok := item.(string); ok && strings.TrimSpace(str) != "" {
					entry.SelectedOptionIDs = append(entry.SelectedOptionIDs, strings.TrimSpace(str))
				}
			}
		}
	}
}
