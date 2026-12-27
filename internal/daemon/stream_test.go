package daemon

import (
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
)

func TestStreamHubInitialPollBeforeFirstFrameIsActive(tester *testing.T) {
	releaseCh := make(chan struct{})
	startedCh := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		select {
		case startedCh <- struct{}{}:
		default:
		}
		select {
		case <-releaseCh:
		case <-req.Context().Done():
		}
	}))
	defer func() {
		close(releaseCh)
		srv.Close()
	}()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      port,
		HTTPPort:  port,
		CSRFToken: "tok",
		Reachable: true,
	})
	defer client.Close()

	hub := NewStreamHub(5 * time.Second)
	defer hub.Close()
	hub.Ensure(client, "default", "conv-pending")
	<-startedCh

	snap, ok := hub.Poll("default", "conv-pending", 0)
	if !ok {
		tester.Fatalf("expected stream snapshot before first frame")
	}
	if !snap.Active || snap.Status != "" || snap.NeedsRefresh {
		tester.Fatalf("expected initial poll before first frame to stay active with empty status, got %+v", snap)
	}
}

func TestStreamHubErrorPreservesMonotonicCursorAndNeedsRefreshAcrossRestart(tester *testing.T) {
	var attempt atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		n := attempt.Add(1)
		writer.Header().Set("Content-Type", "application/connect+json")
		if n == 1 {
			frame1 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING","mainTrajectoryUpdate":{"trajectoryId":"traj-1"}}}`)
			frame2 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING","mainTrajectoryUpdate":{"trajectoryId":"traj-1","stepsUpdate":{"steps":[{"type":"CORTEX_STEP_TYPE_PLANNER_RESPONSE","plannerResponse":{"response":"part 1"}}]}}}}`)
			_, _ = writer.Write(EncodeConnectEnvelope(0, frame1))
			_, _ = writer.Write(EncodeConnectEnvelope(0, frame2))
			_, _ = writer.Write(EncodeConnectEnvelope(connectFlagEndStream, []byte(`{"error":{"code":"internal","message":"daemon stream broken"}}`)))
			return
		}
		frame3 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_IDLE","mainTrajectoryUpdate":{"trajectoryId":"traj-1","stepsUpdate":{"steps":[{"type":"CORTEX_STEP_TYPE_PLANNER_RESPONSE","plannerResponse":{"response":"part 2"}}]}}}}`)
		_, _ = writer.Write(EncodeConnectEnvelope(0, frame3))
		_, _ = writer.Write(EncodeConnectEnvelope(connectFlagEndStream, []byte(`{}`)))
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      port,
		HTTPPort:  port,
		CSRFToken: "tok",
		Reachable: true,
	})
	defer client.Close()

	hub := NewStreamHub(5 * time.Second)
	defer hub.Close()
	hub.Ensure(client, "default", "conv-recover")

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if snap, ok := hub.Peek("default", "conv-recover"); ok && !snap.Active && snap.Cursor >= 3 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	// Even if Ensure is called BEFORE Poll reads the error, unread error/NeedsRefresh
	// and monotonic cursor MUST be preserved.
	hub.Ensure(client, "default", "conv-recover")
	deadline = time.Now().Add(3 * time.Second)
	var afterRestart StreamSnapshot
	for time.Now().Before(deadline) {
		if snap, ok := hub.Peek("default", "conv-recover"); ok && snap.Cursor >= 4 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	var ok bool
	afterRestart, ok = hub.Poll("default", "conv-recover", 2)
	if !ok {
		tester.Fatalf("expected snapshot after restart")
	}
	if !afterRestart.NeedsRefresh || afterRestart.LastError == "" {
		tester.Fatalf("expected preserved NeedsRefresh and LastError across restart, got %+v", afterRestart)
	}
	if afterRestart.Cursor <= 3 {
		tester.Fatalf("expected monotonic cursor > 3 after restart, got %d", afterRestart.Cursor)
	}
	if len(afterRestart.Events) < 2 {
		tester.Fatalf("expected both carried error event (cursor 3) and restarted event (cursor 4), got %+v", afterRestart.Events)
	}
	for idx := 1; idx < len(afterRestart.Events); idx++ {
		if afterRestart.Events[idx].Cursor <= afterRestart.Events[idx-1].Cursor {
			tester.Fatalf("expected strictly increasing cursors, got %+v", afterRestart.Events)
		}
	}
}

func TestStreamHubClearsWaitingStepsOnOmittedProto3Field(tester *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Content-Type", "application/connect+json")
		frame1 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_WAITING_FOR_USER","mainTrajectoryUpdate":{"trajectoryId":"traj-w","waitingSteps":[{"stepIndex":1,"trajectoryId":"traj-w","requestedInteraction":{"runCommand":{"proposedCommandLine":"ls"}}}]}}}`)
		// Proto3 omits empty repeated waitingSteps field once resolved.
		frame2 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING","mainTrajectoryUpdate":{"trajectoryId":"traj-w","stepsUpdate":{"steps":[]}}}}`)
		_, _ = writer.Write(EncodeConnectEnvelope(0, frame1))
		_, _ = writer.Write(EncodeConnectEnvelope(0, frame2))
		_, _ = writer.Write(EncodeConnectEnvelope(connectFlagEndStream, []byte(`{}`)))
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      port,
		HTTPPort:  port,
		CSRFToken: "tok",
		Reachable: true,
	})
	defer client.Close()

	hub := NewStreamHub(5 * time.Second)
	defer hub.Close()
	hub.Ensure(client, "default", "conv-wait-clear")

	deadline := time.Now().Add(3 * time.Second)
	var snap StreamSnapshot
	for time.Now().Before(deadline) {
		var ok bool
		snap, ok = hub.Peek("default", "conv-wait-clear")
		if ok && snap.Cursor >= 2 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if len(snap.WaitingSteps) != 0 {
		tester.Fatalf("expected omitted proto3 waitingSteps in mainTrajectoryUpdate to clear stale waiting steps, got %+v", snap.WaitingSteps)
	}
}

func TestStreamHubStopHomeCancelsGoroutinesCleanly(tester *testing.T) {
	var mu sync.Mutex
	started := 0
	cancelled := 0
	startedCh := make(chan struct{}, 3)
	releaseB := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		writer.Header().Set("Content-Type", "application/connect+json")
		frame := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING"}}`)
		_, _ = writer.Write(EncodeConnectEnvelope(0, frame))
		if flusher, ok := writer.(http.Flusher); ok {
			flusher.Flush()
		}
		mu.Lock()
		started++
		mu.Unlock()
		startedCh <- struct{}{}

		select {
		case <-req.Context().Done():
			mu.Lock()
			cancelled++
			mu.Unlock()
		case <-releaseB:
		}
	}))
	defer func() {
		close(releaseB)
		srv.Close()
	}()
	port := srv.Listener.Addr().(*net.TCPAddr).Port
	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      port,
		HTTPPort:  port,
		CSRFToken: "tok",
		Reachable: true,
	})
	defer client.Close()

	hub := NewStreamHub(5 * time.Second)
	defer hub.Close()
	hub.Ensure(client, "home-a", "conv-1")
	hub.Ensure(client, "home-a", "conv-2")
	hub.Ensure(client, "home-b", "conv-3")

	for range 3 {
		select {
		case <-startedCh:
		case <-time.After(3 * time.Second):
			tester.Fatalf("timed out waiting for streams to start")
		}
	}

	// Wait until frame 1 is processed on conv-1 so cursor >= 1.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if snap, ok := hub.Peek("home-a", "conv-1"); ok && snap.Cursor >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	hub.StopHome("home-a")

	if _, ok := hub.Peek("home-a", "conv-1"); ok {
		tester.Fatalf("expected home-a conv-1 to be removed after StopHome")
	}
	if _, ok := hub.Peek("home-a", "conv-2"); ok {
		tester.Fatalf("expected home-a conv-2 to be removed after StopHome")
	}
	snapB, okB := hub.Peek("home-b", "conv-3")
	if !okB || !snapB.Active {
		tester.Fatalf("expected home-b conv-3 to stay active after StopHome(home-a), got ok=%v snap=%+v", okB, snapB)
	}

	// Re-attaching home-a conv-1 must preserve monotonic cursor (>= 1 -> next event >= 2).
	hub.Ensure(client, "home-a", "conv-1")
	deadline = time.Now().Add(2 * time.Second)
	var restarted StreamSnapshot
	for time.Now().Before(deadline) {
		if snap, ok := hub.Peek("home-a", "conv-1"); ok && snap.Cursor >= 2 {
			restarted = snap
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if restarted.Cursor < 2 {
		tester.Fatalf("expected monotonic cursor >= 2 after StopHome and re-Ensure, got %+v", restarted)
	}

	hub.Close()
	mu.Lock()
	gotCancelled := cancelled
	mu.Unlock()
	if gotCancelled < 2 {
		tester.Fatalf("expected StopHome to cancel at least 2 home-a goroutines, got %d", gotCancelled)
	}
}
