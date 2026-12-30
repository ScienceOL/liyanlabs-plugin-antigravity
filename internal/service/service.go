package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/sessions"
)

const defaultHomesCacheTTL = 10 * time.Second

type Options struct {
	Env             *discovery.EnvSnapshot
	IncludeWSL      bool
	DaemonProbeOpts discovery.DaemonProbeOptions
	StreamIdleTTL   time.Duration
	HomesCacheTTL   time.Duration
}

type cachedDaemonClient struct {
	endpoint discovery.DaemonEndpoint
	client   *daemon.Client
}

type Service struct {
	env             discovery.EnvSnapshot
	includeWSL      bool
	daemonProbeOpts discovery.DaemonProbeOptions
	streamHub       *daemon.StreamHub

	homesMu          sync.Mutex
	cachedHomes      []discovery.Home
	cachedDefaultID  string
	homesCachedUntil time.Time
	homesCacheTTL    time.Duration

	clientMu   sync.Mutex
	clients    map[string]*cachedDaemonClient
	readCache  *threadReadCache
	modelNames *modelDisplayCache
}

func New(opts Options) *Service {
	env := discovery.ResolveEnvironment()
	if opts.Env != nil {
		env = *opts.Env
	}
	homesTTL := opts.HomesCacheTTL
	if homesTTL <= 0 {
		homesTTL = defaultHomesCacheTTL
	}
	return &Service{
		env:             env,
		includeWSL:      opts.IncludeWSL,
		daemonProbeOpts: opts.DaemonProbeOpts,
		streamHub:       daemon.NewStreamHub(opts.StreamIdleTTL),
		homesCacheTTL:   homesTTL,
		clients:         map[string]*cachedDaemonClient{},
		readCache:       newThreadReadCache(),
		modelNames:      newModelDisplayCache(),
	}
}

func (svc *Service) Close() error {
	if svc == nil {
		return nil
	}
	svc.clientMu.Lock()
	homeIDs := make([]string, 0, len(svc.clients))
	clients := make([]*cachedDaemonClient, 0, len(svc.clients))
	for key, entry := range svc.clients {
		homeIDs = append(homeIDs, key)
		clients = append(clients, entry)
		delete(svc.clients, key)
	}
	svc.clientMu.Unlock()
	if svc.streamHub != nil {
		for _, homeID := range homeIDs {
			svc.streamHub.StopHome(homeID)
		}
		svc.streamHub.Close()
	}
	for _, entry := range clients {
		if entry != nil && entry.client != nil {
			entry.client.Close()
		}
	}
	return nil
}

func (svc *Service) Dispatch(ctx context.Context, toolName string, rawArgs json.RawMessage, callCtx CallContext) (any, error) {
	switch strings.TrimSpace(toolName) {
	case "antigravity.overview":
		return svc.handleOverview(ctx, rawArgs)
	case "antigravity.account.status":
		return svc.handleAccountStatus(ctx, rawArgs)
	case "antigravity.threads.list":
		return svc.handleThreadsList(ctx, rawArgs)
	case "antigravity.thread.read":
		return svc.handleThreadRead(ctx, rawArgs)
	case "antigravity.turn.poll":
		return svc.handleTurnPoll(ctx, rawArgs)
	case "antigravity.models.list":
		return svc.handleModelsList(ctx, rawArgs)
	case "antigravity.task.status":
		return svc.handleTaskStatus(ctx, rawArgs)
	case "antigravity.thread.start":
		return svc.handleThreadStart(ctx, rawArgs, callCtx)
	case "antigravity.turn.send":
		return svc.handleTurnSend(ctx, rawArgs)
	case "antigravity.turn.cancel":
		return svc.handleTurnCancel(ctx, rawArgs)
	case "antigravity.approval.respond":
		return svc.handleApprovalRespond(ctx, rawArgs)
	case "antigravity.thread.manage":
		return svc.handleThreadManage(ctx, rawArgs)
	case "antigravity.thread.delete":
		return svc.handleThreadDelete(ctx, rawArgs)
	default:
		return nil, fmt.Errorf("unknown Antigravity tool %q", toolName)
	}
}

func (svc *Service) discoverHomes(ctx context.Context, bypassCache bool) ([]discovery.Home, string) {
	if !bypassCache {
		svc.homesMu.Lock()
		if len(svc.cachedHomes) > 0 && time.Now().Before(svc.homesCachedUntil) {
			homes := append([]discovery.Home(nil), svc.cachedHomes...)
			defaultID := svc.cachedDefaultID
			svc.homesMu.Unlock()
			return homes, defaultID
		}
		svc.homesMu.Unlock()
	}
	homes, defaultHomeID := discovery.DiscoverHomes(ctx, svc.env, svc.includeWSL)
	svc.homesMu.Lock()
	svc.cachedHomes = append([]discovery.Home(nil), homes...)
	svc.cachedDefaultID = defaultHomeID
	svc.homesCachedUntil = time.Now().Add(svc.homesCacheTTL)
	svc.homesMu.Unlock()
	return homes, defaultHomeID
}

func (svc *Service) resolveHome(ctx context.Context, requestedHomeID string) (discovery.Home, error) {
	return svc.resolveHomeWithRefresh(ctx, requestedHomeID, false)
}

func (svc *Service) resolveHomeWithRefresh(ctx context.Context, requestedHomeID string, bypassCache bool) (discovery.Home, error) {
	homes, defaultHomeID := svc.discoverHomes(ctx, bypassCache)
	if len(homes) == 0 {
		return discovery.Home{}, errors.New("no Antigravity home directory could be resolved")
	}
	trimmed := strings.TrimSpace(requestedHomeID)
	if trimmed == "" {
		trimmed = defaultHomeID
	}
	for _, home := range homes {
		if home.HomeID == trimmed {
			return home, nil
		}
	}
	if !bypassCache {
		homes, defaultHomeID = svc.discoverHomes(ctx, true)
		if trimmed == "" {
			trimmed = defaultHomeID
		}
		for _, home := range homes {
			if home.HomeID == trimmed {
				return home, nil
			}
		}
	}
	return discovery.Home{}, fmt.Errorf("Antigravity home %q not found", trimmed)
}

func (svc *Service) daemonClient(ctx context.Context, home discovery.Home) (*daemon.Client, discovery.DaemonEndpoint, bool) {
	endpoint, ok := discovery.DiscoverDaemon(ctx, home.Path, svc.daemonProbeOpts)
	if !ok || !endpoint.Reachable {
		svc.evictClient(home.HomeID)
		return nil, discovery.DaemonEndpoint{}, false
	}
	for {
		var evicted *daemon.Client
		svc.clientMu.Lock()
		if cached, exists := svc.clients[home.HomeID]; exists {
			if sameDaemonEndpoint(cached.endpoint, endpoint) {
				client := cached.client
				svc.clientMu.Unlock()
				return client, endpoint, true
			}
			evicted = cached.client
			delete(svc.clients, home.HomeID)
		}
		if evicted == nil {
			client := daemon.NewClient(endpoint)
			svc.clients[home.HomeID] = &cachedDaemonClient{
				endpoint: endpoint,
				client:   client,
			}
			svc.clientMu.Unlock()
			return client, endpoint, true
		}
		svc.clientMu.Unlock()
		if svc.streamHub != nil {
			svc.streamHub.StopHome(home.HomeID)
		}
		evicted.Close()
	}
}

func sameDaemonEndpoint(left discovery.DaemonEndpoint, right discovery.DaemonEndpoint) bool {
	return left.PID == right.PID &&
		left.Port == right.Port &&
		left.Scheme == right.Scheme &&
		left.CSRFToken == right.CSRFToken
}

func (svc *Service) evictClient(homeID string) {
	svc.clientMu.Lock()
	cached, exists := svc.clients[homeID]
	if exists {
		delete(svc.clients, homeID)
	}
	svc.clientMu.Unlock()
	if svc.streamHub != nil {
		svc.streamHub.StopHome(homeID)
	}
	if exists && cached != nil && cached.client != nil {
		cached.client.Close()
	}
}

func validateThreadID(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("threadId is required")
	}
	if err := sessions.ValidateConversationID(raw); err != nil {
		return "", err
	}
	return raw, nil
}

func decodeToolArgs(raw json.RawMessage, target any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(trimmed))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("invalid arguments: unexpected trailing tokens")
	}
	return nil
}
