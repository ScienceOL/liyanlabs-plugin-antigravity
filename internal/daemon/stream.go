package daemon

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	connectFlagCompressed = 0x01
	connectFlagEndStream  = 0x02
	maxConnectFrameBytes  = 16 << 20
	defaultMaxBufferItems = 512
	defaultIdleTTL        = 2 * time.Minute
)

// EncodeConnectEnvelope wraps a JSON payload in the 5-byte Connect streaming envelope.
func EncodeConnectEnvelope(flags byte, payload []byte) []byte {
	frame := make([]byte, 5+len(payload))
	frame[0] = flags
	binary.BigEndian.PutUint32(frame[1:5], uint32(len(payload)))
	copy(frame[5:], payload)
	return frame
}

// ReadConnectEnvelope reads one 5-byte Connect envelope frame from reader.
func ReadConnectEnvelope(reader io.Reader) (byte, []byte, error) {
	var header [5]byte
	if _, err := io.ReadFull(reader, header[:]); err != nil {
		return 0, nil, err
	}
	flags := header[0]
	length := binary.BigEndian.Uint32(header[1:5])
	if length > maxConnectFrameBytes {
		return 0, nil, fmt.Errorf("connect frame exceeds maximum size (%d bytes)", length)
	}
	body := make([]byte, length)
	if length > 0 {
		if _, err := io.ReadFull(reader, body); err != nil {
			return 0, nil, err
		}
	}
	if flags&connectFlagCompressed != 0 && len(body) > 0 {
		gzReader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		uncompressed, readErr := io.ReadAll(io.LimitReader(gzReader, maxConnectFrameBytes))
		_ = gzReader.Close()
		if readErr != nil {
			return 0, nil, readErr
		}
		body = uncompressed
	}
	return flags, body, nil
}

type StreamEvent struct {
	Cursor                int64                  `json:"cursor"`
	Status                string                 `json:"status,omitempty"`
	TrajectoryID          string                 `json:"trajectoryId,omitempty"`
	Steps                 []TrajectoryStep       `json:"steps,omitempty"`
	StepIndices           []int                  `json:"stepIndices,omitempty"`
	StepOffset            int                    `json:"stepOffset,omitempty"`
	WaitingSteps          []StreamWaitingStep    `json:"waitingSteps,omitempty"`
	HasWaitingStepsUpdate bool                   `json:"-"`
	ContextWindowUsage    *ContextWindowMetadata `json:"contextWindowUsage,omitempty"`
	Error                 string                 `json:"error,omitempty"`
	Timestamp             string                 `json:"timestamp"`
}

type StreamSnapshot struct {
	ConversationID     string
	Status             string
	TrajectoryID       string
	Cursor             int64
	Events             []StreamEvent
	WaitingSteps       []StreamWaitingStep
	ContextWindowUsage *ContextWindowMetadata
	Active             bool
	LastError          string
	NeedsRefresh       bool
}

type conversationStream struct {
	mu                 sync.Mutex
	conversationID     string
	client             *Client
	cancel             context.CancelFunc
	done               chan struct{}
	status             string
	trajectoryID       string
	cursor             int64
	events             []StreamEvent
	waitingSteps       []StreamWaitingStep
	contextWindowUsage *ContextWindowMetadata
	active             bool
	lastError          string
	needsRefresh       bool
	refreshDelivered   bool
	terminalDelivered  bool
	lastTouch          time.Time
	maxEvents          int
}

func (stream *conversationStream) pushEvent(evt StreamEvent) {
	stream.mu.Lock()
	defer stream.mu.Unlock()
	stream.cursor++
	evt.Cursor = stream.cursor
	evt.Timestamp = time.Now().UTC().Format(time.RFC3339)
	if evt.Status != "" {
		stream.status = evt.Status
		if isIdleStreamStatus(evt.Status) && !evt.HasWaitingStepsUpdate && evt.WaitingSteps == nil {
			stream.waitingSteps = nil
		}
	}
	if evt.TrajectoryID != "" {
		stream.trajectoryID = evt.TrajectoryID
	}
	if evt.HasWaitingStepsUpdate || evt.WaitingSteps != nil {
		if len(evt.WaitingSteps) == 0 {
			stream.waitingSteps = nil
		} else {
			copied := make([]StreamWaitingStep, len(evt.WaitingSteps))
			copy(copied, evt.WaitingSteps)
			stream.waitingSteps = copied
		}
	}
	if evt.ContextWindowUsage != nil {
		stream.contextWindowUsage = evt.ContextWindowUsage
	}
	if evt.Error != "" {
		stream.lastError = evt.Error
		stream.needsRefresh = true
		stream.refreshDelivered = false
		stream.terminalDelivered = false
	} else if stream.refreshDelivered {
		stream.lastError = ""
		stream.needsRefresh = false
	}
	stream.events = append(stream.events, evt)
	if len(stream.events) > stream.maxEvents {
		stream.events = append([]StreamEvent(nil), stream.events[len(stream.events)-stream.maxEvents:]...)
	}
}

func (stream *conversationStream) snapshot(afterCursor int64, consume bool) StreamSnapshot {
	stream.mu.Lock()
	defer stream.mu.Unlock()
	stream.lastTouch = time.Now()
	outEvents := make([]StreamEvent, 0, len(stream.events))
	for _, evt := range stream.events {
		if evt.Cursor > afterCursor {
			outEvents = append(outEvents, evt)
		}
	}
	waitingCopy := make([]StreamWaitingStep, len(stream.waitingSteps))
	copy(waitingCopy, stream.waitingSteps)
	var ctxCopy *ContextWindowMetadata
	if stream.contextWindowUsage != nil {
		val := *stream.contextWindowUsage
		ctxCopy = &val
	}
	needsRefresh := stream.needsRefresh || (!stream.active && stream.lastError != "")
	lastError := stream.lastError
	if consume {
		if needsRefresh || lastError != "" {
			stream.refreshDelivered = true
			if stream.active {
				stream.needsRefresh = false
				stream.lastError = ""
			}
		}
		if !stream.active {
			stream.terminalDelivered = true
		}
	}
	return StreamSnapshot{
		ConversationID:     stream.conversationID,
		Status:             stream.status,
		TrajectoryID:       stream.trajectoryID,
		Cursor:             stream.cursor,
		Events:             outEvents,
		WaitingSteps:       waitingCopy,
		ContextWindowUsage: ctxCopy,
		Active:             stream.active,
		LastError:          lastError,
		NeedsRefresh:       needsRefresh,
	}
}

func isIdleStreamStatus(raw string) bool {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "CASCADE_RUN_STATUS_IDLE", "RUN_STATE_IDLE", "IDLE", "DONE", "COMPLETED":
		return true
	default:
		return false
	}
}

type StreamHub struct {
	mu         sync.Mutex
	streams    map[string]*conversationStream
	lastCursor map[string]int64
	idleTTL    time.Duration
	closed     bool
	wg         sync.WaitGroup
}

func NewStreamHub(idleTTL time.Duration) *StreamHub {
	if idleTTL <= 0 {
		idleTTL = defaultIdleTTL
	}
	return &StreamHub{
		streams:    map[string]*conversationStream{},
		lastCursor: map[string]int64{},
		idleTTL:    idleTTL,
	}
}

func (hub *StreamHub) recordMaxCursor(key string, cursor int64) {
	if hub == nil {
		return
	}
	hub.mu.Lock()
	if cursor > hub.lastCursor[key] {
		hub.lastCursor[key] = cursor
	}
	hub.mu.Unlock()
}

func (hub *StreamHub) Ensure(client *Client, homeID string, conversationID string) {
	if hub == nil || client == nil || conversationID == "" {
		return
	}
	key := homeID + "\x00" + conversationID
	hub.mu.Lock()
	if hub.closed {
		hub.mu.Unlock()
		return
	}
	hub.pruneIdleLocked()
	prevCursor := hub.lastCursor[key]
	var (
		carryEvents       []StreamEvent
		carryError        string
		carryNeedsRefresh bool
		oldCancel         context.CancelFunc
	)
	if existing, exists := hub.streams[key]; exists {
		existing.mu.Lock()
		active := existing.active
		sameClient := existing.client == client
		existing.lastTouch = time.Now()
		if existing.cursor > prevCursor {
			prevCursor = existing.cursor
		}
		if active && sameClient {
			existing.mu.Unlock()
			hub.mu.Unlock()
			return
		}
		if active {
			oldCancel = existing.cancel
		}
		if !existing.refreshDelivered && (existing.needsRefresh || existing.lastError != "") {
			carryError = existing.lastError
			carryNeedsRefresh = true
			if len(existing.events) > 0 {
				carryEvents = append([]StreamEvent(nil), existing.events...)
			}
		}
		existing.mu.Unlock()
	}
	hub.lastCursor[key] = prevCursor
	streamCtx, cancel := context.WithCancel(context.Background())
	entry := &conversationStream{
		conversationID: conversationID,
		client:         client,
		cancel:         cancel,
		done:           make(chan struct{}),
		cursor:         prevCursor,
		events:         carryEvents,
		active:         true,
		lastError:      carryError,
		needsRefresh:   carryNeedsRefresh,
		lastTouch:      time.Now(),
		maxEvents:      defaultMaxBufferItems,
	}
	hub.streams[key] = entry
	hub.wg.Add(1)
	hub.mu.Unlock()

	if oldCancel != nil {
		oldCancel()
	}

	go func() {
		defer hub.wg.Done()
		defer close(entry.done)
		defer cancel()
		defer func() {
			entry.mu.Lock()
			entry.active = false
			finalCursor := entry.cursor
			entry.mu.Unlock()
			hub.recordMaxCursor(key, finalCursor)
		}()
		hub.runStream(streamCtx, client, entry)
	}()
}

func (hub *StreamHub) ResetStatusForNewTurn(homeID string, conversationID string) {
	if hub == nil {
		return
	}
	key := homeID + "\x00" + conversationID
	hub.mu.Lock()
	entry, exists := hub.streams[key]
	hub.mu.Unlock()
	if !exists {
		return
	}
	entry.mu.Lock()
	if entry.active && isIdleStreamStatus(entry.status) {
		entry.status = ""
	}
	entry.lastTouch = time.Now()
	entry.mu.Unlock()
}

func (hub *StreamHub) Peek(homeID string, conversationID string) (StreamSnapshot, bool) {
	if hub == nil {
		return StreamSnapshot{}, false
	}
	key := homeID + "\x00" + conversationID
	hub.mu.Lock()
	hub.pruneIdleLocked()
	entry, exists := hub.streams[key]
	hub.mu.Unlock()
	if !exists {
		return StreamSnapshot{}, false
	}
	return entry.snapshot(0, false), true
}

// PollPendingOrActive returns a snapshot from an active stream bound to client,
// or from a recently terminated stream whose terminal/error state has not yet
// been delivered to a poll consumer. Returns (_, false) when a caller should
// call Ensure to start or restart the stream.
func (hub *StreamHub) PollPendingOrActive(client *Client, homeID string, conversationID string, afterCursor int64) (StreamSnapshot, bool) {
	if hub == nil {
		return StreamSnapshot{}, false
	}
	key := homeID + "\x00" + conversationID
	hub.mu.Lock()
	hub.pruneIdleLocked()
	entry, exists := hub.streams[key]
	hub.mu.Unlock()
	if !exists {
		return StreamSnapshot{}, false
	}
	entry.mu.Lock()
	useExisting := (entry.active && (client == nil || entry.client == client)) || (!entry.active && !entry.terminalDelivered)
	entry.mu.Unlock()
	if !useExisting {
		return StreamSnapshot{}, false
	}
	return entry.snapshot(afterCursor, true), true
}

func (hub *StreamHub) Poll(homeID string, conversationID string, afterCursor int64) (StreamSnapshot, bool) {
	if hub == nil {
		return StreamSnapshot{}, false
	}
	key := homeID + "\x00" + conversationID
	hub.mu.Lock()
	hub.pruneIdleLocked()
	entry, exists := hub.streams[key]
	hub.mu.Unlock()
	if !exists {
		return StreamSnapshot{}, false
	}
	return entry.snapshot(afterCursor, true), true
}

func (hub *StreamHub) Stop(homeID string, conversationID string) {
	if hub == nil {
		return
	}
	key := homeID + "\x00" + conversationID
	hub.mu.Lock()
	entry, exists := hub.streams[key]
	if exists {
		entry.mu.Lock()
		if entry.cursor > hub.lastCursor[key] {
			hub.lastCursor[key] = entry.cursor
		}
		entry.mu.Unlock()
		delete(hub.streams, key)
	}
	hub.mu.Unlock()
	if exists && entry.cancel != nil {
		entry.cancel()
	}
	if exists && entry.done != nil {
		<-entry.done
	}
}

func (hub *StreamHub) StopHome(homeID string) {
	if hub == nil {
		return
	}
	prefix := homeID + "\x00"
	hub.mu.Lock()
	entries := make([]*conversationStream, 0)
	for key, entry := range hub.streams {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		entry.mu.Lock()
		if entry.cursor > hub.lastCursor[key] {
			hub.lastCursor[key] = entry.cursor
		}
		entry.mu.Unlock()
		entries = append(entries, entry)
		delete(hub.streams, key)
	}
	hub.mu.Unlock()
	for _, entry := range entries {
		if entry.cancel != nil {
			entry.cancel()
		}
	}
	for _, entry := range entries {
		if entry.done != nil {
			<-entry.done
		}
	}
}

func (hub *StreamHub) Close() {
	if hub == nil {
		return
	}
	hub.mu.Lock()
	hub.closed = true
	entries := make([]*conversationStream, 0, len(hub.streams))
	for key, entry := range hub.streams {
		entries = append(entries, entry)
		delete(hub.streams, key)
	}
	hub.mu.Unlock()
	for _, entry := range entries {
		if entry.cancel != nil {
			entry.cancel()
		}
	}
	hub.wg.Wait()
}

func (hub *StreamHub) pruneIdleLocked() {
	now := time.Now()
	for key, entry := range hub.streams {
		entry.mu.Lock()
		idle := now.Sub(entry.lastTouch) > hub.idleTTL
		cancel := entry.cancel
		cursor := entry.cursor
		entry.mu.Unlock()
		if idle {
			if cursor > hub.lastCursor[key] {
				hub.lastCursor[key] = cursor
			}
			delete(hub.streams, key)
			if cancel != nil {
				cancel()
			}
		}
	}
}

func (hub *StreamHub) runStream(ctx context.Context, client *Client, entry *conversationStream) {
	reqPayload, err := json.Marshal(StreamAgentStateUpdatesRequest{
		ConversationID: entry.conversationID,
		SubscriberID:   uuid.NewString(),
		InitialStepsPageBounds: &StreamStepsPageBounds{
			StartIndex:        0,
			EndIndexExclusive: 50,
		},
		TrajectoryVerbosity: VerbosityProdUI,
	})
	if err != nil {
		return
	}
	envelope := EncodeConnectEnvelope(0, reqPayload)
	endpointURL := fmt.Sprintf("%s/%s/StreamAgentStateUpdates", client.endpoint.BaseURL(), ServiceLanguageServer)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpointURL, bytes.NewReader(envelope))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/connect+json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", client.endpoint.CSRFToken)
	req.Header.Del("Origin")

	resp, err := client.streamClient.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			entry.pushEvent(StreamEvent{Error: client.redactSecret(err.Error())})
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		if ctx.Err() == nil {
			entry.pushEvent(StreamEvent{Error: fmt.Sprintf("StreamAgentStateUpdates refused redirect (HTTP %d)", resp.StatusCode)})
		}
		return
	}
	if resp.StatusCode != http.StatusOK {
		if ctx.Err() == nil {
			entry.pushEvent(StreamEvent{Error: fmt.Sprintf("StreamAgentStateUpdates returned HTTP %d", resp.StatusCode)})
		}
		return
	}

	// Auto-close idle stream goroutine watchdog.
	doneCh := make(chan struct{})
	defer close(doneCh)
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-doneCh:
				return
			case <-ctx.Done():
				return
			case <-ticker.C:
				entry.mu.Lock()
				idle := time.Since(entry.lastTouch) > hub.idleTTL
				cancel := entry.cancel
				entry.mu.Unlock()
				if idle && cancel != nil {
					cancel()
					return
				}
			}
		}
	}()

	for {
		flags, body, readErr := ReadConnectEnvelope(resp.Body)
		if readErr != nil {
			if ctx.Err() == nil {
				if errors.Is(readErr, io.EOF) {
					entry.markUnexpectedDisconnectIfActive()
				} else {
					entry.pushEvent(StreamEvent{Error: client.redactSecret(readErr.Error())})
				}
			}
			return
		}
		if flags&connectFlagEndStream != 0 {
			var endPayload struct {
				Error *connectErrorPayload `json:"error,omitempty"`
			}
			if json.Unmarshal(body, &endPayload) == nil && endPayload.Error != nil && endPayload.Error.Message != "" {
				entry.pushEvent(StreamEvent{Error: client.redactSecret(endPayload.Error.Message)})
			} else if ctx.Err() == nil {
				entry.markUnexpectedDisconnectIfActive()
			}
			return
		}
		var frame StreamAgentStateUpdateFrame
		if json.Unmarshal(body, &frame) != nil || frame.Update == nil {
			continue
		}
		evt := StreamEvent{
			Status:             frame.Update.Status,
			ContextWindowUsage: frame.Update.ContextWindowUsage,
		}
		if evt.Status == "" {
			evt.Status = frame.Update.RunState
		}
		if frame.Update.MainTrajectoryUpdate != nil {
			mtu := frame.Update.MainTrajectoryUpdate
			evt.TrajectoryID = mtu.TrajectoryID
			evt.HasWaitingStepsUpdate = true
			if mtu.StepsUpdate != nil {
				evt.Steps = mtu.StepsUpdate.Steps
				evt.StepIndices = mtu.StepsUpdate.Indices
				evt.StepOffset = mtu.StepsUpdate.StepOffset
			}
			if mtu.WaitingSteps != nil {
				evt.WaitingSteps = mtu.WaitingSteps
			}
		}
		entry.pushEvent(evt)
	}
}

func (stream *conversationStream) markUnexpectedDisconnectIfActive() {
	stream.mu.Lock()
	defer stream.mu.Unlock()
	if !isIdleStreamStatus(stream.status) {
		stream.needsRefresh = true
		stream.refreshDelivered = false
		stream.terminalDelivered = false
	}
}
