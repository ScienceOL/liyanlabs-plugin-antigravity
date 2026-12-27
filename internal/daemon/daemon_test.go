package daemon

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
)

func TestFlexInt64DecodesStringsAndNumbers(tester *testing.T) {
	var payload struct {
		A FlexInt64 `json:"a"`
		B FlexInt64 `json:"b"`
		C FlexInt64 `json:"c"`
	}
	if err := json.Unmarshal([]byte(`{"a":"4294967296","b":123,"c":null}`), &payload); err != nil {
		tester.Fatalf("unmarshal failed: %v", err)
	}
	if payload.A.Int64() != 4294967296 || payload.B.Int64() != 123 || payload.C.Int64() != 0 {
		tester.Fatalf("unexpected decoded values: %+v", payload)
	}

	for _, bad := range []string{`""`, `"   "`, `"NaN"`, `"Inf"`, `"-Inf"`, `"+Infinity"`, `"1e30"`, `"1.5"`, `1.5`} {
		var dst FlexInt64
		if err := json.Unmarshal([]byte(bad), &dst); err == nil {
			tester.Fatalf("expected FlexInt64 to reject %s, got %d", bad, dst)
		}
	}
}

func TestLoopbackClientsRefuseRedirectsAndDoNotForwardCSRF(tester *testing.T) {
	const secret = "loopback-only-csrf-secret"
	var targetHits atomic.Int32
	var leakedCSRF atomic.Bool
	targetSrv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		targetHits.Add(1)
		if req.Header.Get("x-antigravity-csrf-token") != "" {
			leakedCSRF.Store(true)
		}
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(`{"authResult":{"hasValidAuth":true}}`))
	}))
	defer targetSrv.Close()

	redirectHandler := http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		http.Redirect(writer, req, targetSrv.URL+req.URL.Path, http.StatusFound)
	})
	redirectHTTP := httptest.NewServer(redirectHandler)
	defer redirectHTTP.Close()
	redirectHTTPS := httptest.NewTLSServer(redirectHandler)
	defer redirectHTTPS.Close()

	httpPort := redirectHTTP.Listener.Addr().(*net.TCPAddr).Port
	httpsPort := redirectHTTPS.Listener.Addr().(*net.TCPAddr).Port

	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      httpPort,
		HTTPPort:  httpPort,
		HTTPSPort: httpsPort,
		CSRFToken: secret,
		Reachable: true,
	})
	defer client.Close()

	if _, err := client.GetAuthStatus(context.Background()); err == nil || !strings.Contains(err.Error(), "302") {
		tester.Fatalf("expected unary HTTP 302 redirect refusal, got err=%v", err)
	}

	// Force HTTPS fallback path by pointing primary HTTP to an immediately closed port.
	deadListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		tester.Fatalf("listen temp port: %v", err)
	}
	closedPort := deadListener.Addr().(*net.TCPAddr).Port
	_ = deadListener.Close()

	fallbackClient := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      closedPort,
		HTTPPort:  closedPort,
		HTTPSPort: httpsPort,
		CSRFToken: secret,
		Reachable: true,
	})
	defer fallbackClient.Close()
	if _, err := fallbackClient.GetAuthStatus(context.Background()); err == nil {
		tester.Fatalf("expected HTTPS fallback to refuse 302 redirect")
	}

	// Verify streamClient also refuses redirects.
	hub := NewStreamHub(5 * time.Second)
	defer hub.Close()
	hub.Ensure(client, "default", "conv-redirect")
	deadline := time.Now().Add(2 * time.Second)
	var snap StreamSnapshot
	for time.Now().Before(deadline) {
		var ok bool
		snap, ok = hub.Peek("default", "conv-redirect")
		if ok && !snap.Active && snap.LastError != "" {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if snap.LastError == "" || !strings.Contains(snap.LastError, "302") {
		tester.Fatalf("expected streamClient 302 redirect refusal error, got snap=%+v", snap)
	}
	if targetHits.Load() != 0 || leakedCSRF.Load() {
		tester.Fatalf("redirect target must never be contacted or receive CSRF token: hits=%d leaked=%v", targetHits.Load(), leakedCSRF.Load())
	}
}

func TestUnaryHeadersAndSecretRedaction(tester *testing.T) {
	const secret = "super-secret-csrf-token-xyz"
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Connect-Protocol-Version") != "1" {
			tester.Errorf("missing Connect-Protocol-Version header")
		}
		if req.Header.Get("x-antigravity-csrf-token") != secret {
			tester.Errorf("missing csrf token header")
		}
		if req.Header.Get("Origin") != "" {
			tester.Errorf("Origin header must not be sent, got %q", req.Header.Get("Origin"))
		}
		switch req.URL.Path {
		case "/" + ServiceLanguageServer + "/GetAuthStatus":
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"authResult":{"hasValidAuth":true,"isGcpTos":true,"projectId":"proj-gcp","location":"global"}}`))
		case "/" + ServiceConversation + "/DeleteConversation":
			writer.WriteHeader(http.StatusForbidden)
			_, _ = writer.Write([]byte(`{"code":"permission_denied","message":"rejected token ` + secret + `"}`))
		default:
			writer.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port

	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      port,
		HTTPPort:  port,
		CSRFToken: secret,
		Reachable: true,
	})
	defer client.Close()

	authResp, err := client.GetAuthStatus(context.Background())
	if err != nil || !authResp.AuthResult.HasValidAuth || authResp.AuthResult.ProjectID != "proj-gcp" {
		tester.Fatalf("unexpected auth status: resp=%+v err=%v", authResp, err)
	}

	delErr := client.DeleteConversation(context.Background(), "conv-1")
	if delErr == nil {
		tester.Fatalf("expected error from DeleteConversation")
	}
	if strings.Contains(delErr.Error(), secret) {
		tester.Fatalf("error leaked CSRF token: %s", delErr.Error())
	}
	if !strings.Contains(delErr.Error(), "[redacted]") {
		tester.Fatalf("expected redacted placeholder in error: %s", delErr.Error())
	}
}

func TestStreamAgentStateUpdatesConnectFraming(tester *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Content-Type") != "application/connect+json" {
			tester.Errorf("unexpected Content-Type: %q", req.Header.Get("Content-Type"))
		}
		flags, reqBody, err := ReadConnectEnvelope(req.Body)
		if err != nil || flags != 0 {
			tester.Errorf("failed to read connect request envelope: flags=%d err=%v", flags, err)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}
		var streamReq StreamAgentStateUpdatesRequest
		if err := json.Unmarshal(reqBody, &streamReq); err != nil || streamReq.ConversationID != "conv-stream" {
			tester.Errorf("unexpected stream request: %+v err=%v", streamReq, err)
			writer.WriteHeader(http.StatusBadRequest)
			return
		}

		writer.Header().Set("Content-Type", "application/connect+json")
		frame1 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_RUNNING","mainTrajectoryUpdate":{"trajectoryId":"traj-1","stepsUpdate":{"steps":[{"type":"CORTEX_STEP_TYPE_PLANNER_RESPONSE","plannerResponse":{"response":"Working on it"}}]}},"contextWindowUsage":{"estimatedTokensUsed":"1200","maxContextTokens":"1000000"}}}`)
		_, _ = writer.Write(EncodeConnectEnvelope(0, frame1))

		// Also test gzip-compressed frame.
		frame2 := []byte(`{"update":{"status":"CASCADE_RUN_STATUS_IDLE","mainTrajectoryUpdate":{"trajectoryId":"traj-1","waitingSteps":[]}}}`)
		var gzBuf bytes.Buffer
		gzWriter := gzip.NewWriter(&gzBuf)
		_, _ = gzWriter.Write(frame2)
		_ = gzWriter.Close()
		_, _ = writer.Write(EncodeConnectEnvelope(connectFlagCompressed, gzBuf.Bytes()))
		_, _ = writer.Write(EncodeConnectEnvelope(connectFlagEndStream, []byte(`{}`)))
	}))
	defer srv.Close()
	port := srv.Listener.Addr().(*net.TCPAddr).Port

	client := NewClient(discovery.DaemonEndpoint{
		Scheme:    "http",
		Port:      port,
		HTTPPort:  port,
		CSRFToken: "stream-csrf",
		Reachable: true,
	})
	defer client.Close()

	hub := NewStreamHub(5 * time.Second)
	defer hub.Close()
	hub.Ensure(client, "default", "conv-stream")

	deadline := time.Now().Add(3 * time.Second)
	var snap StreamSnapshot
	for time.Now().Before(deadline) {
		var ok bool
		snap, ok = hub.Poll("default", "conv-stream", 0)
		if ok && len(snap.Events) >= 2 {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if len(snap.Events) != 2 {
		tester.Fatalf("expected 2 streamed events, got %d: %+v", len(snap.Events), snap)
	}
	if snap.Status != "CASCADE_RUN_STATUS_IDLE" || snap.TrajectoryID != "traj-1" {
		tester.Fatalf("unexpected stream snapshot state: %+v", snap)
	}
	if snap.ContextWindowUsage == nil || snap.ContextWindowUsage.EstimatedTokensUsed.Int64() != 1200 {
		tester.Fatalf("unexpected contextWindowUsage: %+v", snap.ContextWindowUsage)
	}
}
