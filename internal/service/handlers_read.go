package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/sessions"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/usage"
)

func (svc *Service) handleOverview(ctx context.Context, rawArgs json.RawMessage) (OverviewDTO, error) {
	var empty struct{}
	if err := decodeToolArgs(rawArgs, &empty); err != nil {
		return OverviewDTO{}, err
	}
	homes, defaultHomeID := svc.discoverHomes(ctx, true)
	homeStatuses := make([]HomeStatusDTO, 0, len(homes))
	anyConnected := false
	var defaultConfig discovery.ConfigSnapshot
	defaultConfigLoaded := false

	for _, home := range homes {
		info, statErr := os.Stat(home.Path)
		exists := statErr == nil && info.IsDir()
		_, endpoint, running := svc.daemonClient(ctx, home)
		if running {
			anyConnected = true
		}
		dbPath := filepath.Join(home.Path, "conversation_summaries.db")
		_, dbStatErr := os.Stat(dbPath)
		offlineAvailable := dbStatErr == nil
		threadCount := 0
		if offlineAvailable {
			if summaries, err := sessions.ListSummaries(ctx, home.Path, false); err == nil {
				threadCount = len(summaries)
			}
		}
		status := HomeStatusDTO{
			HomeID:                home.HomeID,
			Label:                 home.Label,
			Kind:                  string(home.Kind),
			Distro:                home.Distro,
			Path:                  home.Path,
			Exists:                exists,
			DaemonRunning:         running,
			OfflineStoreAvailable: offlineAvailable,
			ThreadCount:           threadCount,
		}
		if running {
			status.DaemonKind = endpoint.Kind
			status.LSVersion = endpoint.LSVersion
			status.Scheme = endpoint.Scheme
			status.Port = endpoint.Port
		}
		homeStatuses = append(homeStatuses, status)
		if !defaultConfigLoaded && (home.HomeID == defaultHomeID || defaultHomeID == "") {
			defaultConfig = discovery.LoadConfig(home.ConfigDir)
			defaultConfigLoaded = true
		}
	}
	if defaultConfig.Projects == nil {
		defaultConfig.Projects = []discovery.ProjectInfo{}
	}

	summary := "Antigravity daemon offline; offline SQLite history available when present."
	if anyConnected {
		summary = "Connected to local Antigravity daemon."
	}
	return OverviewDTO{
		Connected:     anyConnected,
		DefaultHomeID: defaultHomeID,
		Homes:         homeStatuses,
		Projects:      defaultConfig.Projects,
		UserSettings:  defaultConfig.UserSettings,
		Summary:       summary,
	}, nil
}

func (svc *Service) handleAccountStatus(ctx context.Context, rawArgs json.RawMessage) (AccountStatusDTO, error) {
	var params struct {
		HomeID  string `json:"homeId"`
		Refresh bool   `json:"refresh"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return AccountStatusDTO{}, err
	}
	home, err := svc.resolveHomeWithRefresh(ctx, params.HomeID, params.Refresh)
	if err != nil {
		return AccountStatusDTO{}, err
	}
	localStats := usage.ComputeLocalStats(home.Path, params.Refresh)
	dto := AccountStatusDTO{
		HomeID:         home.HomeID,
		DaemonRunning:  false,
		BillingMode:    usage.BillingModeUnknown,
		QuotaAvailable: false,
		Buckets:        []usage.QuotaBucketDTO{},
		LocalStats:     localStats,
		FetchedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	client, endpoint, running := svc.daemonClient(ctx, home)
	if !running {
		dto.Warnings = []string{"Antigravity daemon is not running; displaying offline local statistics only."}
		return dto, nil
	}
	dto.DaemonRunning = true
	dto.LSVersion = endpoint.LSVersion

	var (
		authResp       *daemon.GetAuthStatusResponse
		codeAssistResp *daemon.GetLoadCodeAssistResponse
		userStatusResp *daemon.GetUserStatusResponse
		quotaResp      *daemon.RetrieveUserQuotaSummaryResponse
		modelCfgResp   *daemon.GetCascadeModelConfigDataResponse
		warnMu         sync.Mutex
		warnings       []string
	)
	addWarn := func(msg string) {
		warnMu.Lock()
		warnings = append(warnings, msg)
		warnMu.Unlock()
	}

	rpcCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(5)
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.GetAuthStatus(rpcCtx); rpcErr == nil {
			authResp = &resp
		} else {
			addWarn("GetAuthStatus unavailable.")
		}
	}()
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.GetLoadCodeAssist(rpcCtx); rpcErr == nil {
			codeAssistResp = &resp
		}
	}()
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.GetUserStatus(rpcCtx); rpcErr == nil {
			userStatusResp = &resp
		}
	}()
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.RetrieveUserQuotaSummary(rpcCtx); rpcErr == nil {
			quotaResp = &resp
		}
	}()
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.GetCascadeModelConfigData(rpcCtx); rpcErr == nil {
			modelCfgResp = &resp
		}
	}()
	wg.Wait()

	synthesized := usage.SynthesizeAccount(authResp, codeAssistResp, userStatusResp, quotaResp, modelCfgResp)
	dto.Account = synthesized.Account
	dto.BillingMode = synthesized.BillingMode
	dto.QuotaAvailable = synthesized.QuotaAvailable
	dto.Buckets = synthesized.Buckets
	dto.PromptCredits = synthesized.PromptCredits
	dto.FlowCredits = synthesized.FlowCredits
	dto.PlanName = synthesized.PlanName
	dto.TeamsTier = synthesized.TeamsTier
	if len(warnings) > 0 {
		dto.Warnings = warnings
	}
	return dto, nil
}

func (svc *Service) handleThreadsList(ctx context.Context, rawArgs json.RawMessage) (ThreadsListDTO, error) {
	var params struct {
		HomeID           string `json:"homeId"`
		Cursor           string `json:"cursor"`
		Limit            int    `json:"limit"`
		Workspace        string `json:"workspace"`
		ProjectID        string `json:"projectId"`
		Archived         *bool  `json:"archived"`
		Pinned           *bool  `json:"pinned"`
		Search           string `json:"search"`
		IncludeSubagents bool   `json:"includeSubagents"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return ThreadsListDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return ThreadsListDTO{}, err
	}
	cfg := discovery.LoadConfig(home.ConfigDir)
	projectByID := make(map[string]discovery.ProjectInfo, len(cfg.Projects))
	for _, proj := range cfg.Projects {
		projectByID[proj.ID] = proj
	}

	merged := map[string]*ThreadSummaryDTO{}
	if summaries, sqlErr := sessions.ListSummaries(ctx, home.Path, params.IncludeSubagents); sqlErr == nil {
		for _, rec := range summaries {
			item := summaryRecordToDTO(home.HomeID, rec, projectByID)
			copied := item
			merged[rec.ID] = &copied
		}
	}

	client, _, running := svc.daemonClient(ctx, home)
	if running {
		liveConvs := fetchAllLiveConversations(ctx, client)
		for _, conv := range liveConvs {
			if existing, ok := merged[conv.ID]; ok {
				mergeLiveConversation(existing, conv, projectByID)
			} else {
				dto := liveConversationToDTO(home.HomeID, conv, projectByID)
				merged[conv.ID] = &dto
			}
		}
	}

	workspaceSet := map[string]struct{}{}
	allItems := make([]ThreadSummaryDTO, 0, len(merged))
	for _, item := range merged {
		for _, ws := range item.Workspaces {
			if ws != "" {
				workspaceSet[ws] = struct{}{}
			}
		}
		if item.Workspace != "" {
			workspaceSet[item.Workspace] = struct{}{}
		}
		if !params.IncludeSubagents && (item.NestingDepth > 0 || item.ParentConversationID != "") {
			continue
		}
		allItems = append(allItems, *item)
	}

	// Apply filters.
	wantArchived := false
	if params.Archived != nil {
		wantArchived = *params.Archived
	}
	workspaceFilter := discovery.NormalizeWorkspacePath(params.Workspace)
	searchFilter := strings.ToLower(strings.TrimSpace(params.Search))
	filtered := make([]ThreadSummaryDTO, 0, len(allItems))
	for _, item := range allItems {
		if item.Archived != wantArchived {
			continue
		}
		if params.Pinned != nil && item.Pinned != *params.Pinned {
			continue
		}
		if params.ProjectID != "" && item.ProjectID != params.ProjectID {
			continue
		}
		if workspaceFilter != "" && !matchesWorkspace(item, workspaceFilter) {
			continue
		}
		if searchFilter != "" && !matchesSearch(item, searchFilter) {
			continue
		}
		filtered = append(filtered, item)
	}

	sort.Slice(filtered, func(left int, right int) bool {
		if filtered[left].Pinned != filtered[right].Pinned {
			return filtered[left].Pinned
		}
		if cmp := compareTimestampStrings(filtered[left].UpdatedAt, filtered[right].UpdatedAt); cmp != 0 {
			return cmp > 0
		}
		return filtered[left].ID > filtered[right].ID
	})

	limit := params.Limit
	if limit <= 0 {
		limit = 30
	}
	if limit > 100 {
		limit = 100
	}
	offset := 0
	if strings.TrimSpace(params.Cursor) != "" {
		if parsed, parseErr := strconv.Atoi(strings.TrimSpace(params.Cursor)); parseErr == nil && parsed > 0 {
			offset = parsed
		}
	}
	total := len(filtered)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := filtered[offset:end]
	nextCursor := ""
	if end < total {
		nextCursor = strconv.Itoa(end)
	}

	workspaces := make([]string, 0, len(workspaceSet))
	for ws := range workspaceSet {
		workspaces = append(workspaces, ws)
	}
	sort.Strings(workspaces)

	return BoundThreadsListDTO(ThreadsListDTO{
		HomeID:        home.HomeID,
		DaemonRunning: running,
		Items:         page,
		NextCursor:    nextCursor,
		Total:         total,
		Projects:      cfg.Projects,
		Workspaces:    workspaces,
	}, offset), nil
}

func (svc *Service) handleThreadRead(ctx context.Context, rawArgs json.RawMessage) (ThreadReadDTO, error) {
	var params struct {
		HomeID     string `json:"homeId"`
		ThreadID   string `json:"threadId"`
		TurnOffset *int   `json:"turnOffset"`
		Limit      int    `json:"limit"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return ThreadReadDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return ThreadReadDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return ThreadReadDTO{}, err
	}
	cfg := discovery.LoadConfig(home.ConfigDir)
	projectByID := make(map[string]discovery.ProjectInfo, len(cfg.Projects))
	for _, proj := range cfg.Projects {
		projectByID[proj.ID] = proj
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var summary ThreadSummaryDTO
	foundSummary := false
	if rec, ok, sqlErr := sessions.LookupSummary(ctx, home.Path, threadID); sqlErr == nil && ok {
		summary = summaryRecordToDTO(home.HomeID, rec, projectByID)
		foundSummary = true
	}

	client, _, running := svc.daemonClient(ctx, home)
	var (
		allTurns     []ThreadTurnDTO
		approvals    []PendingApprovalDTO
		trajectoryID string
		totalSteps   int
		contextUsage *ContextUsageDTO
		source       string
		cursor       int64
	)

	if running {
		if snap, ok := svc.loadDaemonThreadSnapshot(ctx, client, home.HomeID, threadID, params.TurnOffset != nil, summary.RunState); ok {
			source = snap.source
			totalSteps = snap.totalSteps
			allTurns = snap.turns
			approvals = snap.approvals
			trajectoryID = snap.trajectoryID
			contextUsage = snap.contextUsage
			if snap.liveConv != nil {
				if !foundSummary {
					summary = liveConversationToDTO(home.HomeID, *snap.liveConv, projectByID)
					foundSummary = true
				} else {
					mergeLiveConversation(&summary, *snap.liveConv, projectByID)
				}
			}
		}
	}
	if source == "" {
		entries, transErr := sessions.ReadTranscript(home.Path, threadID)
		if transErr == nil {
			source = "transcript"
			totalSteps = len(entries)
			allTurns = ConvertTranscriptEntries(entries)
			approvals = []PendingApprovalDTO{}
		} else if foundSummary {
			source = "transcript"
			allTurns = []ThreadTurnDTO{}
			approvals = []PendingApprovalDTO{}
		} else {
			return ThreadReadDTO{}, fmt.Errorf("Antigravity thread %q not found", threadID)
		}
	}

	if !foundSummary {
		summary = ThreadSummaryDTO{
			ID:        threadID,
			HomeID:    home.HomeID,
			Title:     deriveFallbackTitle(allTurns, threadID),
			RunState:  "idle",
			StepCount: totalSteps,
			Source:    source,
		}
	}
	if summary.StepCount < totalSteps {
		summary.StepCount = totalSteps
	}
	if len(approvals) > 0 {
		summary.RunState = "waiting"
	}

	totalTurns := len(allTurns)
	start := 0
	end := totalTurns
	if params.TurnOffset == nil {
		if totalTurns > limit {
			start = totalTurns - limit
		}
	} else {
		start = *params.TurnOffset
		if start < 0 {
			start = 0
		}
		if start > totalTurns {
			start = totalTurns
		}
		end = start + limit
		if end > totalTurns {
			end = totalTurns
		}
	}
	modelLookup, _ := svc.modelNames.get(home.HomeID)
	pagedTurns := cloneTurnsWithModelNames(allTurns[start:end], modelLookup)
	if contextUsage != nil && contextUsage.ModelDisplayName == "" && contextUsage.Model != "" {
		if display := resolvePlaceholderModel(contextUsage.Model, modelLookup); display != contextUsage.Model {
			contextUsage.ModelDisplayName = display
		}
	}
	hasMore := start > 0

	activeTurnID := ""
	if len(pagedTurns) > 0 {
		lastTurn := pagedTurns[len(pagedTurns)-1]
		if summary.RunState == "running" || summary.RunState == "waiting" || lastTurn.Status == "running" || lastTurn.Status == "waiting" {
			activeTurnID = lastTurn.ID
		}
	}

	if running && (summary.RunState == "running" || summary.RunState == "waiting" || len(approvals) > 0) {
		svc.streamHub.Ensure(client, home.HomeID, threadID)
	}
	if snap, ok := svc.streamHub.Peek(home.HomeID, threadID); ok {
		cursor = snap.Cursor
		if snap.Status != "" {
			normalized := NormalizeRunState(snap.Status)
			if normalized != "idle" || summary.RunState == "running" {
				summary.RunState = normalized
			}
		}
		if source != "daemon" && len(approvals) == 0 && len(snap.WaitingSteps) > 0 {
			approvals = ExtractStreamWaitingApprovals(snap.WaitingSteps, firstNonEmpty(snap.TrajectoryID, trajectoryID))
		}
		if contextUsage == nil && snap.ContextWindowUsage != nil {
			contextUsage = &ContextUsageDTO{
				EstimatedTokensUsed: snap.ContextWindowUsage.EstimatedTokensUsed.Int64(),
				MaxContextTokens:    snap.ContextWindowUsage.MaxContextTokens.Int64(),
			}
		}
	}
	if approvals == nil {
		approvals = []PendingApprovalDTO{}
	}

	dto := ThreadReadDTO{
		HomeID:           home.HomeID,
		Thread:           summary,
		DaemonRunning:    running,
		Source:           source,
		TrajectoryID:     trajectoryID,
		Turns:            pagedTurns,
		TotalTurns:       totalTurns,
		TurnOffset:       start,
		HasMore:          hasMore,
		TotalSteps:       totalSteps,
		ActiveTurnID:     activeTurnID,
		PendingApprovals: approvals,
		ContextUsage:     contextUsage,
		Cursor:           cursor,
	}
	return BoundThreadReadDTO(dto), nil
}

func (svc *Service) handleTurnPoll(ctx context.Context, rawArgs json.RawMessage) (TurnPollDTO, error) {
	var params struct {
		HomeID      string `json:"homeId"`
		ThreadID    string `json:"threadId"`
		AfterCursor int64  `json:"afterCursor"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return TurnPollDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return TurnPollDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return TurnPollDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	if !running {
		return TurnPollDTO{
			HomeID:           home.HomeID,
			ThreadID:         threadID,
			DaemonRunning:    false,
			RunState:         "idle",
			Active:           false,
			Cursor:           params.AfterCursor,
			Events:           []PollEventDTO{},
			PendingApprovals: []PendingApprovalDTO{},
		}, nil
	}

	snap, exists := svc.streamHub.PollPendingOrActive(client, home.HomeID, threadID, params.AfterCursor)
	if !exists {
		svc.streamHub.Ensure(client, home.HomeID, threadID)
		snap, exists = svc.streamHub.Poll(home.HomeID, threadID, params.AfterCursor)
	}
	if !exists {
		return TurnPollDTO{
			HomeID:           home.HomeID,
			ThreadID:         threadID,
			DaemonRunning:    true,
			RunState:         "idle",
			Active:           false,
			Cursor:           params.AfterCursor,
			Events:           []PollEventDTO{},
			PendingApprovals: []PendingApprovalDTO{},
		}, nil
	}

	events := make([]PollEventDTO, 0, len(snap.Events))
	for _, evt := range snap.Events {
		if evt.Error != "" {
			events = append(events, PollEventDTO{
				Cursor:    evt.Cursor,
				Type:      "error",
				Text:      evt.Error,
				Timestamp: evt.Timestamp,
			})
		}
		if evt.Status != "" {
			events = append(events, PollEventDTO{
				Cursor:    evt.Cursor,
				Type:      "status",
				Status:    NormalizeRunState(evt.Status),
				Timestamp: evt.Timestamp,
			})
		}
		for idx, step := range evt.Steps {
			stepIdx := evt.StepOffset + idx
			if idx < len(evt.StepIndices) {
				stepIdx = evt.StepIndices[idx]
			}
			items := ConvertSingleStep(step, stepIdx)
			for itemIdx := range items {
				itemCopy := items[itemIdx]
				events = append(events, PollEventDTO{
					Cursor:    evt.Cursor,
					Type:      "step",
					StepIndex: stepIdx,
					Item:      &itemCopy,
					Timestamp: evt.Timestamp,
				})
			}
		}
		if len(evt.WaitingSteps) > 0 {
			events = append(events, PollEventDTO{
				Cursor:    evt.Cursor,
				Type:      "waiting",
				Timestamp: evt.Timestamp,
			})
		}
		if evt.ContextWindowUsage != nil {
			events = append(events, PollEventDTO{
				Cursor:    evt.Cursor,
				Type:      "context",
				Timestamp: evt.Timestamp,
			})
		}
	}

	approvals := ExtractStreamWaitingApprovals(snap.WaitingSteps, snap.TrajectoryID)
	runState := NormalizeRunState(snap.Status)
	if snap.Active && snap.Status == "" {
		runState = "running"
	}
	if len(approvals) > 0 {
		runState = "waiting"
	}
	var ctxUsage *ContextUsageDTO
	if snap.ContextWindowUsage != nil {
		ctxUsage = &ContextUsageDTO{
			EstimatedTokensUsed: snap.ContextWindowUsage.EstimatedTokensUsed.Int64(),
			MaxContextTokens:    snap.ContextWindowUsage.MaxContextTokens.Int64(),
		}
	}
	needsRefresh := snap.NeedsRefresh || (!snap.Active && snap.LastError != "")
	cursor := snap.Cursor
	if cursor < params.AfterCursor {
		cursor = params.AfterCursor
	}
	dto := TurnPollDTO{
		HomeID:           home.HomeID,
		ThreadID:         threadID,
		DaemonRunning:    true,
		RunState:         runState,
		Active:           snap.Active && (runState == "running" || runState == "waiting" || runState == "cancelling"),
		Cursor:           cursor,
		Events:           events,
		PendingApprovals: approvals,
		ContextUsage:     ctxUsage,
		NeedsRefresh:     needsRefresh,
		Error:            snap.LastError,
	}
	return BoundTurnPollDTO(dto), nil
}

func (svc *Service) handleModelsList(ctx context.Context, rawArgs json.RawMessage) (ModelsListDTO, error) {
	var params struct {
		HomeID string `json:"homeId"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return ModelsListDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return ModelsListDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	if !running {
		return ModelsListDTO{
			HomeID:        home.HomeID,
			DaemonRunning: false,
			Models:        []ModelInfoDTO{},
		}, nil
	}

	var (
		cfgResp   *daemon.GetCascadeModelConfigDataResponse
		availResp *daemon.GetAvailableModelsResponse
	)
	rpcCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.GetCascadeModelConfigData(rpcCtx); rpcErr == nil {
			cfgResp = &resp
		}
	}()
	go func() {
		defer wg.Done()
		if resp, rpcErr := client.GetAvailableModels(rpcCtx); rpcErr == nil {
			availResp = &resp
		}
	}()
	wg.Wait()

	defaultModel := ""
	if cfgResp != nil && cfgResp.DefaultOverrideModelConfig != nil {
		defaultModel = firstNonEmpty(
			cfgResp.DefaultOverrideModelConfig.ModelOrAlias.Model,
			cfgResp.DefaultOverrideModelConfig.ModelOrAlias.Alias,
		)
	}

	availByKey := map[string]daemon.AvailableModelEntry{}
	if availResp != nil {
		for key, entry := range availResp.Response.Models {
			availByKey[key] = entry
			if entry.Model != "" {
				availByKey[entry.Model] = entry
			}
		}
	}

	seen := map[string]struct{}{}
	models := make([]ModelInfoDTO, 0, 16)
	if cfgResp != nil {
		for _, cfg := range cfgResp.ClientModelConfigs {
			modelID := firstNonEmpty(cfg.ModelOrAlias.Model, cfg.ModelID, cfg.ModelOrAlias.Alias)
			if modelID == "" {
				continue
			}
			if _, dup := seen[modelID]; dup {
				continue
			}
			seen[modelID] = struct{}{}
			item := ModelInfoDTO{
				ID:             modelID,
				Alias:          strings.TrimSpace(cfg.ModelOrAlias.Alias),
				DisplayName:    firstNonEmpty(cfg.Label, modelID),
				Description:    strings.TrimSpace(cfg.Description),
				TagTitle:       strings.TrimSpace(cfg.TagTitle),
				SupportsImages: cfg.SupportsImages,
				IsDefault:      defaultModel != "" && (modelID == defaultModel || cfg.ModelOrAlias.Alias == defaultModel),
			}
			if cfg.QuotaInfo != nil {
				if cfg.QuotaInfo.RemainingFraction != nil {
					frac := *cfg.QuotaInfo.RemainingFraction
					if !math.IsNaN(frac) && !math.IsInf(frac, 0) && frac >= 0 && frac <= 1 {
						item.RemainingFraction = &frac
					}
				}
				item.ResetTime = strings.TrimSpace(cfg.QuotaInfo.ResetTime)
			}
			if extra, ok := availByKey[modelID]; ok {
				enrichModelFromAvailable(&item, extra)
			} else if cfg.ModelID != "" {
				if extra, ok := availByKey[cfg.ModelID]; ok {
					enrichModelFromAvailable(&item, extra)
				}
			}
			models = append(models, item)
		}
	}
	if availResp != nil {
		extraKeys := make([]string, 0, len(availResp.Response.Models))
		for key := range availResp.Response.Models {
			extraKeys = append(extraKeys, key)
		}
		sort.Strings(extraKeys)
		for _, key := range extraKeys {
			entry := availResp.Response.Models[key]
			modelID := firstNonEmpty(entry.Model, key)
			if _, dup := seen[modelID]; dup {
				continue
			}
			seen[modelID] = struct{}{}
			item := ModelInfoDTO{
				ID:               modelID,
				DisplayName:      firstNonEmpty(entry.DisplayName, modelID),
				Description:      strings.TrimSpace(entry.Description),
				TagTitle:         strings.TrimSpace(entry.TagTitle),
				SupportsImages:   entry.SupportsImages,
				SupportsThinking: entry.SupportsThinking,
				MaxTokens:        entry.MaxTokens.Int64(),
				MaxOutputTokens:  entry.MaxOutputTokens.Int64(),
				APIProvider:      strings.TrimSpace(entry.APIProvider),
				ModelProvider:    strings.TrimSpace(entry.ModelProvider),
				IsDefault:        defaultModel != "" && modelID == defaultModel,
			}
			models = append(models, item)
		}
	}
	if defaultModel == "" && len(models) > 0 {
		defaultModel = models[0].ID
		models[0].IsDefault = true
	}

	svc.modelNames.put(home.HomeID, models)
	return ModelsListDTO{
		HomeID:        home.HomeID,
		DaemonRunning: true,
		DefaultModel:  defaultModel,
		Models:        models,
	}, nil
}

func (svc *Service) handleTaskStatus(ctx context.Context, rawArgs json.RawMessage) (TaskStatusDTO, error) {
	var params struct {
		HomeID   string `json:"homeId"`
		ThreadID string `json:"threadId"`
	}
	if err := decodeToolArgs(rawArgs, &params); err != nil {
		return TaskStatusDTO{}, err
	}
	threadID, err := validateThreadID(params.ThreadID)
	if err != nil {
		return TaskStatusDTO{}, err
	}
	home, err := svc.resolveHome(ctx, params.HomeID)
	if err != nil {
		return TaskStatusDTO{}, err
	}
	client, _, running := svc.daemonClient(ctx, home)
	dto := TaskStatusDTO{
		HomeID:           home.HomeID,
		ThreadID:         threadID,
		DaemonRunning:    running,
		RunState:         "idle",
		PendingApprovals: []PendingApprovalDTO{},
	}

	if rec, ok, sqlErr := sessions.LookupSummary(ctx, home.Path, threadID); sqlErr == nil && ok {
		dto.Title = rec.Title
		dto.StepCount = rec.StepCount
		dto.UpdatedAt = rec.LastModifiedISO
		if rec.NotFullyIdle {
			dto.RunState = "running"
		}
	}

	if running {
		if snap, ok := svc.streamHub.Peek(home.HomeID, threadID); ok {
			if snap.Status != "" {
				dto.RunState = NormalizeRunState(snap.Status)
			}
			if len(snap.WaitingSteps) > 0 {
				dto.PendingApprovals = ExtractStreamWaitingApprovals(snap.WaitingSteps, snap.TrajectoryID)
			}
			dto.LastError = snap.LastError
		}
		if stepsResp, stepsErr := client.GetCascadeTrajectorySteps(ctx, threadID, 0); stepsErr == nil {
			dto.StepCount = len(stepsResp.Steps)
			_, approvals, _ := ConvertTrajectorySteps(stepsResp.Steps, "")
			if approvals == nil {
				approvals = []PendingApprovalDTO{}
			}
			dto.PendingApprovals = approvals
		}
		if conv, ok := findLiveConversation(ctx, client, threadID); ok {
			dto.Title = firstNonEmpty(conv.Annotations.Title, dto.Title)
			dto.RunState = NormalizeRunState(conv.State.RunState)
			dto.UpdatedAt = firstNonEmpty(conv.State.UpdateTime, dto.UpdatedAt)
		}
	}
	if len(dto.PendingApprovals) > 0 {
		dto.RunState = "waiting"
	}
	dto.PendingApprovalCount = len(dto.PendingApprovals)
	dto.Active = dto.RunState == "running" || dto.RunState == "waiting" || dto.RunState == "cancelling"
	return dto, nil
}

func fetchAllLiveConversations(ctx context.Context, client *daemon.Client) []daemon.Conversation {
	var all []daemon.Conversation
	pageToken := ""
	for page := 0; page < 5; page++ {
		resp, err := client.ListConversations(ctx, daemon.ListConversationsRequest{
			PageSize:        100,
			IncludeArchived: true,
			PageToken:       pageToken,
		})
		if err != nil {
			break
		}
		all = append(all, resp.Conversations...)
		if strings.TrimSpace(resp.NextPageToken) == "" || len(resp.Conversations) == 0 {
			break
		}
		pageToken = resp.NextPageToken
	}
	return all
}

func findLiveConversation(ctx context.Context, client *daemon.Client, conversationID string) (daemon.Conversation, bool) {
	for _, conv := range fetchAllLiveConversations(ctx, client) {
		if conv.ID == conversationID {
			return conv, true
		}
	}
	return daemon.Conversation{}, false
}

func summaryRecordToDTO(homeID string, rec sessions.SummaryRecord, projects map[string]discovery.ProjectInfo) ThreadSummaryDTO {
	workspace := ""
	if len(rec.Workspaces) > 0 {
		workspace = rec.Workspaces[0]
	}
	projectName := ""
	if proj, ok := projects[rec.ProjectID]; ok {
		projectName = proj.Name
		if workspace == "" {
			workspace = proj.WorkspacePath
		}
	}
	runState := "idle"
	if rec.NotFullyIdle {
		runState = "running"
	}
	title := strings.TrimSpace(rec.Title)
	if title == "" {
		title = firstLinePreview(rec.Preview, 80)
	}
	if title == "" {
		title = rec.ID
	}
	return ThreadSummaryDTO{
		ID:                   rec.ID,
		HomeID:               homeID,
		Title:                shrinkText(title, 200),
		Preview:              shrinkText(strings.TrimSpace(rec.Preview), 280),
		ProjectID:            strings.TrimSpace(rec.ProjectID),
		ProjectName:          projectName,
		Workspace:            workspace,
		Workspaces:           rec.Workspaces,
		RunState:             runState,
		StepCount:            rec.StepCount,
		Archived:             rec.Archived,
		Pinned:               rec.Pinned,
		Starred:              rec.Starred,
		ParentConversationID: strings.TrimSpace(rec.ParentConversationID),
		NestingDepth:         rec.NestingDepth,
		UpdatedAt:            rec.LastModifiedISO,
		Source:               "sqlite",
	}
}

func liveConversationToDTO(homeID string, conv daemon.Conversation, projects map[string]discovery.ProjectInfo) ThreadSummaryDTO {
	projectName := ""
	workspace := ""
	if proj, ok := projects[conv.Metadata.ProjectID]; ok {
		projectName = proj.Name
		workspace = proj.WorkspacePath
	}
	title := strings.TrimSpace(conv.Annotations.Title)
	if title == "" {
		title = firstLinePreview(conv.State.Summary, 80)
	}
	if title == "" {
		title = conv.ID
	}
	var workspaces []string
	if workspace != "" {
		workspaces = []string{workspace}
	}
	tags := conv.Annotations.Tags
	if len(tags) == 0 {
		tags = conv.Metadata.Tags
	}
	return ThreadSummaryDTO{
		ID:                   conv.ID,
		HomeID:               homeID,
		Title:                shrinkText(title, 200),
		Preview:              shrinkText(strings.TrimSpace(conv.State.Summary), 280),
		ProjectID:            strings.TrimSpace(conv.Metadata.ProjectID),
		ProjectName:          projectName,
		Workspace:            workspace,
		Workspaces:           workspaces,
		RunState:             NormalizeRunState(conv.State.RunState),
		Archived:             conv.Annotations.Archived != nil && *conv.Annotations.Archived,
		Pinned:               conv.Annotations.Pinned != nil && *conv.Annotations.Pinned,
		Starred:              conv.Annotations.Starred != nil && *conv.Annotations.Starred,
		Tags:                 tags,
		ParentConversationID: strings.TrimSpace(conv.Metadata.ParentConversationID),
		CreatedAt:            strings.TrimSpace(conv.Metadata.CreateTime),
		UpdatedAt:            firstNonEmpty(conv.State.UpdateTime, conv.Metadata.CreateTime),
		Source:               "daemon",
	}
}

func mergeLiveConversation(target *ThreadSummaryDTO, conv daemon.Conversation, projects map[string]discovery.ProjectInfo) {
	if title := strings.TrimSpace(conv.Annotations.Title); title != "" {
		target.Title = shrinkText(title, 200)
	}
	if summary := strings.TrimSpace(conv.State.Summary); summary != "" && target.Preview == "" {
		target.Preview = shrinkText(summary, 280)
	}
	if conv.Metadata.ProjectID != "" {
		target.ProjectID = conv.Metadata.ProjectID
		if proj, ok := projects[conv.Metadata.ProjectID]; ok {
			target.ProjectName = proj.Name
			if target.Workspace == "" {
				target.Workspace = proj.WorkspacePath
			}
		}
	}
	if conv.State.RunState != "" {
		target.RunState = NormalizeRunState(conv.State.RunState)
	}
	if conv.Annotations.Archived != nil {
		target.Archived = *conv.Annotations.Archived
	}
	if conv.Annotations.Pinned != nil {
		target.Pinned = *conv.Annotations.Pinned
	}
	if conv.Annotations.Starred != nil {
		target.Starred = *conv.Annotations.Starred
	}
	if len(conv.Annotations.Tags) > 0 {
		target.Tags = conv.Annotations.Tags
	} else if len(conv.Metadata.Tags) > 0 && len(target.Tags) == 0 {
		target.Tags = conv.Metadata.Tags
	}
	if conv.Metadata.CreateTime != "" {
		target.CreatedAt = conv.Metadata.CreateTime
	}
	if conv.State.UpdateTime != "" && (target.UpdatedAt == "" || compareTimestampStrings(conv.State.UpdateTime, target.UpdatedAt) > 0) {
		target.UpdatedAt = conv.State.UpdateTime
	}
	if conv.Metadata.ParentConversationID != "" {
		target.ParentConversationID = conv.Metadata.ParentConversationID
	}
	target.Source = "merged"
}

func compareTimestampStrings(left string, right string) int {
	leftTime, leftOK := sessions.ParseTimestamp(left)
	rightTime, rightOK := sessions.ParseTimestamp(right)
	switch {
	case leftOK && rightOK:
		if leftTime.After(rightTime) {
			return 1
		}
		if leftTime.Before(rightTime) {
			return -1
		}
		return 0
	case leftOK && !rightOK:
		return 1
	case !leftOK && rightOK:
		return -1
	default:
		return strings.Compare(left, right)
	}
}

func extractContextUsage(resp daemon.GetCascadeTrajectoryGeneratorMetadataResponse) *ContextUsageDTO {
	if len(resp.GeneratorMetadata) == 0 {
		return nil
	}
	var out ContextUsageDTO
	found := false
	for _, entry := range resp.GeneratorMetadata {
		if entry.ChatModel == nil {
			continue
		}
		cm := entry.ChatModel
		if cm.Model != "" {
			out.Model = cm.Model
		}
		if cm.ModelDisplayName != "" {
			out.ModelDisplayName = cm.ModelDisplayName
		}
		if cm.Usage != nil {
			out.InputTokens += cm.Usage.InputTokens.Int64()
			out.OutputTokens += cm.Usage.OutputTokens.Int64()
			out.ThinkingOutputTokens += cm.Usage.ThinkingOutputTokens.Int64()
			out.CacheReadTokens += cm.Usage.CacheReadTokens.Int64()
			found = true
		}
		if cm.ChatStartMetadata != nil && cm.ChatStartMetadata.ContextWindowMetadata != nil {
			cwm := cm.ChatStartMetadata.ContextWindowMetadata
			if cwm.EstimatedTokensUsed.Int64() > 0 || cwm.MaxContextTokens.Int64() > 0 {
				out.EstimatedTokensUsed = cwm.EstimatedTokensUsed.Int64()
				out.MaxContextTokens = cwm.MaxContextTokens.Int64()
				found = true
			}
		}
	}
	if !found {
		return nil
	}
	return &out
}

func enrichModelFromAvailable(item *ModelInfoDTO, extra daemon.AvailableModelEntry) {
	if item.DisplayName == "" || item.DisplayName == item.ID {
		if extra.DisplayName != "" {
			item.DisplayName = strings.TrimSpace(extra.DisplayName)
		}
	}
	if item.Description == "" {
		item.Description = strings.TrimSpace(extra.Description)
	}
	if item.TagTitle == "" {
		item.TagTitle = strings.TrimSpace(extra.TagTitle)
	}
	item.SupportsImages = item.SupportsImages || extra.SupportsImages
	item.SupportsThinking = extra.SupportsThinking
	item.MaxTokens = extra.MaxTokens.Int64()
	item.MaxOutputTokens = extra.MaxOutputTokens.Int64()
	item.APIProvider = strings.TrimSpace(extra.APIProvider)
	item.ModelProvider = strings.TrimSpace(extra.ModelProvider)
}

func matchesWorkspace(item ThreadSummaryDTO, filter string) bool {
	lowerFilter := strings.ToLower(filter)
	if strings.EqualFold(item.Workspace, filter) || strings.HasPrefix(strings.ToLower(item.Workspace), lowerFilter) {
		return true
	}
	for _, ws := range item.Workspaces {
		if strings.EqualFold(ws, filter) || strings.HasPrefix(strings.ToLower(ws), lowerFilter) {
			return true
		}
	}
	return false
}

func matchesSearch(item ThreadSummaryDTO, needle string) bool {
	fields := []string{item.Title, item.Preview, item.Workspace, item.ProjectName, item.ID}
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	return false
}

func deriveFallbackTitle(turns []ThreadTurnDTO, threadID string) string {
	for _, turn := range turns {
		for _, item := range turn.Items {
			if item.Kind == "user_message" && strings.TrimSpace(item.Text) != "" {
				return firstLinePreview(item.Text, 80)
			}
		}
	}
	return threadID
}
