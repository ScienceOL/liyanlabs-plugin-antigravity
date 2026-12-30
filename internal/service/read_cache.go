package service

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
)

const (
	defaultReadCacheTTL = 30 * time.Second
	maxReadCacheEntries = 24
	defaultModelNameTTL = 5 * time.Minute
)

type cachedThreadRead struct {
	key          string
	fetchedAt    time.Time
	source       string
	trajectoryID string
	totalSteps   int
	turns        []ThreadTurnDTO
	approvals    []PendingApprovalDTO
	contextUsage *ContextUsageDTO
	liveConv     *daemon.Conversation
}

type threadReadCache struct {
	mu      sync.Mutex
	entries map[string]*cachedThreadRead
	order   []string
}

func newThreadReadCache() *threadReadCache {
	return &threadReadCache{
		entries: make(map[string]*cachedThreadRead, maxReadCacheEntries),
	}
}

func threadCacheKey(homeID string, threadID string) string {
	return homeID + "\x00" + threadID
}

func (c *threadReadCache) removeKeyLocked(key string) {
	delete(c.entries, key)
	for i, existing := range c.order {
		if existing == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			return
		}
	}
}

func (c *threadReadCache) get(homeID string, threadID string) (*cachedThreadRead, bool) {
	if c == nil {
		return nil, false
	}
	key := threadCacheKey(homeID, threadID)
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || time.Since(entry.fetchedAt) > defaultReadCacheTTL {
		if ok {
			c.removeKeyLocked(key)
		}
		return nil, false
	}
	return entry, true
}

func (c *threadReadCache) put(homeID string, threadID string, entry *cachedThreadRead) {
	if c == nil || entry == nil {
		return
	}
	key := threadCacheKey(homeID, threadID)
	entry.key = key
	entry.fetchedAt = time.Now()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.removeKeyLocked(key)
	for len(c.order) >= maxReadCacheEntries {
		evict := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, evict)
	}
	c.order = append(c.order, key)
	c.entries[key] = entry
}

func (c *threadReadCache) invalidate(homeID string, threadID string) {
	if c == nil {
		return
	}
	key := threadCacheKey(homeID, threadID)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.removeKeyLocked(key)
}

type modelDisplayCache struct {
	mu        sync.Mutex
	byHome    map[string]map[string]string
	updatedAt map[string]time.Time
}

func newModelDisplayCache() *modelDisplayCache {
	return &modelDisplayCache{
		byHome:    make(map[string]map[string]string),
		updatedAt: make(map[string]time.Time),
	}
}

func (m *modelDisplayCache) put(homeID string, models []ModelInfoDTO) {
	if m == nil || len(models) == 0 {
		return
	}
	lookup := make(map[string]string, len(models)*2)
	for _, entry := range models {
		name := strings.TrimSpace(entry.DisplayName)
		if name == "" || name == entry.ID {
			continue
		}
		if entry.ID != "" {
			lookup[entry.ID] = name
		}
		if entry.Alias != "" {
			lookup[entry.Alias] = name
		}
	}
	m.mu.Lock()
	m.byHome[homeID] = lookup
	m.updatedAt[homeID] = time.Now()
	m.mu.Unlock()
}

func (m *modelDisplayCache) get(homeID string) (map[string]string, bool) {
	if m == nil {
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	lookup, ok := m.byHome[homeID]
	if !ok || time.Since(m.updatedAt[homeID]) > defaultModelNameTTL {
		return nil, false
	}
	return lookup, true
}

func resolvePlaceholderModel(raw string, lookup map[string]string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || len(lookup) == 0 {
		return trimmed
	}
	if strings.HasPrefix(trimmed, "MODEL_PLACEHOLDER_") {
		if display, ok := lookup[trimmed]; ok && display != "" {
			return display
		}
	}
	return trimmed
}

func cloneTurnsWithModelNames(turns []ThreadTurnDTO, lookup map[string]string) []ThreadTurnDTO {
	out := make([]ThreadTurnDTO, len(turns))
	for i, turn := range turns {
		copied := turn
		copied.Model = resolvePlaceholderModel(turn.Model, lookup)
		if len(turn.Items) > 0 {
			copied.Items = make([]ThreadItemDTO, len(turn.Items))
			for j, item := range turn.Items {
				item.Model = resolvePlaceholderModel(item.Model, lookup)
				copied.Items[j] = item
			}
		}
		out[i] = copied
	}
	return out
}

type daemonThreadSnapshot struct {
	source       string
	totalSteps   int
	turns        []ThreadTurnDTO
	approvals    []PendingApprovalDTO
	trajectoryID string
	contextUsage *ContextUsageDTO
	liveConv     *daemon.Conversation
}

func (svc *Service) loadDaemonThreadSnapshot(
	ctx context.Context,
	client *daemon.Client,
	homeID string,
	threadID string,
	allowCache bool,
	summaryRunState string,
) (daemonThreadSnapshot, bool) {
	if allowCache {
		if cached, ok := svc.readCache.get(homeID, threadID); ok {
			snap := daemonThreadSnapshot{
				source:       cached.source,
				totalSteps:   cached.totalSteps,
				turns:        cached.turns,
				approvals:    append([]PendingApprovalDTO(nil), cached.approvals...),
				trajectoryID: cached.trajectoryID,
				liveConv:     cached.liveConv,
			}
			if cached.contextUsage != nil {
				copied := *cached.contextUsage
				snap.contextUsage = &copied
			}
			return snap, true
		}
	}

	var (
		stepsResp daemon.GetCascadeTrajectoryStepsResponse
		stepsErr  error
		metaResp  daemon.GetCascadeTrajectoryGeneratorMetadataResponse
		metaErr   error
		liveConv  daemon.Conversation
		hasLive   bool
		wg        sync.WaitGroup
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		stepsResp, stepsErr = client.GetCascadeTrajectorySteps(ctx, threadID, 0)
	}()
	go func() {
		defer wg.Done()
		metaResp, metaErr = client.GetCascadeTrajectoryGeneratorMetadata(ctx, threadID, 0)
	}()
	go func() {
		defer wg.Done()
		liveConv, hasLive = findLiveConversation(ctx, client, threadID)
	}()
	wg.Wait()

	if stepsErr != nil {
		return daemonThreadSnapshot{}, false
	}

	allTurns, approvals, trajectoryID := ConvertTrajectorySteps(stepsResp.Steps, "")
	var contextUsage *ContextUsageDTO
	if metaErr == nil {
		contextUsage = extractContextUsage(metaResp)
	}
	var livePtr *daemon.Conversation
	effectiveRunState := summaryRunState
	if hasLive {
		copied := liveConv
		livePtr = &copied
		if copied.State.RunState != "" {
			effectiveRunState = copied.State.RunState
		}
	}
	snap := daemonThreadSnapshot{
		source:       "daemon",
		totalSteps:   len(stepsResp.Steps),
		turns:        allTurns,
		approvals:    approvals,
		trajectoryID: trajectoryID,
		contextUsage: contextUsage,
		liveConv:     livePtr,
	}
	if len(approvals) == 0 && NormalizeRunState(effectiveRunState) == "idle" {
		var cachedUsage *ContextUsageDTO
		if contextUsage != nil {
			copied := *contextUsage
			cachedUsage = &copied
		}
		svc.readCache.put(homeID, threadID, &cachedThreadRead{
			source:       snap.source,
			trajectoryID: snap.trajectoryID,
			totalSteps:   snap.totalSteps,
			turns:        snap.turns,
			approvals:    append([]PendingApprovalDTO(nil), snap.approvals...),
			contextUsage: cachedUsage,
			liveConv:     livePtr,
		})
	}
	return snap, true
}
