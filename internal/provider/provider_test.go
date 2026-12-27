package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/service"
)

func TestDecodeBootstrapValidatesConnectionlessPayload(tester *testing.T) {
	localDataDir := tester.TempDir()
	validPayload := map[string]any{
		"protocol": "plugin-provider-bootstrap/2",
		"provider": "antigravity",
		"binding": map[string]any{
			"owner":          "owner-1",
			"deviceId":       "device-1",
			"generation":     2,
			"installationId": "inst-1",
			"capabilityKey":  "antigravity",
			"releaseDigest":  strings.Repeat("a", 64),
		},
		"configurationSchemaDigest": "",
		"configurationVersion":      0,
		"configuration":             map[string]string{},
		"localDataDirectory":        localDataDir,
		"deploymentChannel":         "stable",
	}
	raw, _ := json.Marshal(validPayload)
	cfg, err := DecodeBootstrap(raw)
	if err != nil {
		tester.Fatalf("expected valid connectionless bootstrap, got err: %v", err)
	}
	if cfg.DeploymentChannel != "stable" || cfg.LocalDataDirectory != filepath.Clean(localDataDir) {
		tester.Fatalf("unexpected decoded bootstrap: %+v", cfg)
	}

	delete(validPayload, "deploymentChannel")
	rawWithoutChannel, _ := json.Marshal(validPayload)
	if _, err := DecodeBootstrap(rawWithoutChannel); err != nil {
		tester.Fatalf("expected omitted deploymentChannel to be valid, got err: %v", err)
	}

	badCases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{
			name:   "wrong provider",
			mutate: func(doc map[string]any) { doc["provider"] = "other" },
		},
		{
			name:   "non-empty configuration",
			mutate: func(doc map[string]any) { doc["configuration"] = map[string]string{"home": "~/.gemini/antigravity"} },
		},
		{
			name:   "non-zero configurationVersion",
			mutate: func(doc map[string]any) { doc["configurationVersion"] = 1 },
		},
		{
			name:   "non-empty configurationSchemaDigest",
			mutate: func(doc map[string]any) { doc["configurationSchemaDigest"] = strings.Repeat("b", 64) },
		},
		{
			name:   "invalid deploymentChannel",
			mutate: func(doc map[string]any) { doc["deploymentChannel"] = "staging" },
		},
		{
			name:   "relative localDataDirectory",
			mutate: func(doc map[string]any) { doc["localDataDirectory"] = "relative/path" },
		},
	}
	for _, tc := range badCases {
		cloned := map[string]any{}
		for key, val := range validPayload {
			cloned[key] = val
		}
		tc.mutate(cloned)
		badRaw, _ := json.Marshal(cloned)
		if _, err := DecodeBootstrap(badRaw); err == nil {
			tester.Fatalf("expected rejection for case %q", tc.name)
		}
	}
}

func TestServerMCPProtocolAndStructuredContent(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".gemini", "antigravity")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	env := discovery.EnvSnapshot{HomeDir: fakeUser}
	svc := service.New(service.Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	srv := NewServer(svc)

	futureExpires := time.Now().Add(5 * time.Minute).Unix()
	overviewWithRunnerMeta := fmt.Sprintf(
		`{"jsonrpc":"2.0","id":"req-overview","method":"tools/call","params":{"name":"antigravity.overview","arguments":{},"_meta":{"liyanlabs":{"actor":{"user_id":"14076","role":"operator","is_owner":true},"expiresAt":%d},"extraHostMeta":{"v":1}}}}`,
		futureExpires,
	)
	requests := []string{
		`{"jsonrpc":"2.0","id":"liyanlabs.initialize","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"liyanlabs-runner","version":"1.0.0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`,
		`{"jsonrpc":"2.0","id":"req-list","method":"tools/list","params":{}}`,
		overviewWithRunnerMeta,
		`{"jsonrpc":"2.0","id":"req-missing","method":"tools/call","params":{"name":"antigravity.thread.read","arguments":{"threadId":"does-not-exist"}}}`,
	}
	input := bytes.NewBufferString(strings.Join(requests, "\n") + "\n")
	var output bytes.Buffer

	if err := srv.Serve(context.Background(), input, &output); err != nil {
		tester.Fatalf("serve failed: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 4 {
		tester.Fatalf("expected 4 JSON-RPC responses, got %d: %s", len(lines), output.String())
	}

	responsesByID := map[string]string{}
	for _, line := range lines {
		var envelope struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal([]byte(line), &envelope); err != nil || envelope.ID == "" {
			tester.Fatalf("invalid response envelope: %s", line)
		}
		responsesByID[envelope.ID] = line
	}

	var listResp struct {
		Result struct {
			Tools []map[string]any `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responsesByID["req-list"]), &listResp); err != nil || len(listResp.Result.Tools) != 13 {
		tester.Fatalf("expected 13 tools in tools/list, got %d err=%v", len(listResp.Result.Tools), err)
	}

	var overviewResp struct {
		Result struct {
			Content           []any          `json:"content"`
			StructuredContent map[string]any `json:"structuredContent"`
			IsError           bool           `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responsesByID["req-overview"]), &overviewResp); err != nil || overviewResp.Result.IsError || len(overviewResp.Result.Content) != 0 || overviewResp.Result.StructuredContent == nil {
		tester.Fatalf("unexpected overview response: %s", responsesByID["req-overview"])
	}

	var errResp struct {
		Result struct {
			Content []map[string]string `json:"content"`
			IsError bool                `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(responsesByID["req-missing"]), &errResp); err != nil || !errResp.Result.IsError || len(errResp.Result.Content) != 1 || errResp.Result.Content[0]["type"] != "text" {
		tester.Fatalf("unexpected error response: %s", responsesByID["req-missing"])
	}
}

func TestServerHandlesCancelNotificationsAndStaysAlive(tester *testing.T) {
	fakeUser := tester.TempDir()
	homeDir := filepath.Join(fakeUser, ".gemini", "antigravity")
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir home: %v", err)
	}
	env := discovery.EnvSnapshot{HomeDir: fakeUser}
	svc := service.New(service.Options{Env: &env, IncludeWSL: false})
	defer svc.Close()
	srv := NewServer(svc)

	inReader, inWriter := io.Pipe()
	outReader, outWriter := io.Pipe()
	serveErrCh := make(chan error, 1)
	go func() {
		serveErrCh <- srv.Serve(context.Background(), inReader, outWriter)
		_ = outWriter.Close()
	}()

	scanner := bufio.NewScanner(outReader)
	writeLine := func(line string) {
		tester.Helper()
		if _, err := io.WriteString(inWriter, line+"\n"); err != nil {
			tester.Fatalf("write line failed: %v", err)
		}
	}
	readLine := func() string {
		tester.Helper()
		if !scanner.Scan() {
			tester.Fatalf("expected response line, err=%v", scanner.Err())
		}
		return scanner.Text()
	}

	writeLine(`{"jsonrpc":"2.0","id":"liyanlabs.initialize","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"liyanlabs-runner","version":"1.0.0"}}}`)
	_ = readLine()
	writeLine(`{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`)
	writeLine(`{"jsonrpc":"2.0","method":"notifications/liyanlabs/cancel","params":{"requestId":"550e8400-e29b-41d4-a716-446655440000"}}`)
	writeLine(`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":"550e8400-e29b-41d4-a716-446655440001","reason":"client_timeout"}}`)
	writeLine(`{"jsonrpc":"2.0","id":"req-after-1","method":"tools/call","params":{"name":"antigravity.overview","arguments":{}}}`)
	writeLine(`{"jsonrpc":"2.0","id":"req-after-2","method":"tools/call","params":{"name":"antigravity.threads.list","arguments":{}}}`)

	seen := map[string]bool{}
	for range 2 {
		line := readLine()
		var resp struct {
			ID     string `json:"id"`
			Result struct {
				IsError bool `json:"isError"`
			} `json:"result"`
		}
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			tester.Fatalf("invalid json response: %v (%s)", err, line)
		}
		if resp.Result.IsError {
			tester.Fatalf("expected non-error response for %s: %s", resp.ID, line)
		}
		seen[resp.ID] = true
	}
	if !seen["req-after-1"] || !seen["req-after-2"] {
		tester.Fatalf("expected both concurrent responses after cancel notifications, got %+v", seen)
	}

	_ = inWriter.Close()
	if err := <-serveErrCh; err != nil {
		tester.Fatalf("expected clean server shutdown on EOF, got err: %v", err)
	}
}

func TestServerInboundFrameCapExact1MiBAndReject1MiBPlus1(tester *testing.T) {
	buildPaddedPing := func(targetLen int) string {
		tester.Helper()
		prefix := `{"jsonrpc":"2.0","id":"req-cap","method":"ping","params":{}`
		suffix := `}`
		padLen := targetLen - len(prefix) - len(suffix)
		if padLen < 0 {
			tester.Fatalf("targetLen %d too small", targetLen)
		}
		line := prefix + strings.Repeat(" ", padLen) + suffix
		if len(line) != targetLen {
			tester.Fatalf("built line len %d != %d", len(line), targetLen)
		}
		return line
	}

	runWithPayload := func(payload string, newline string) (string, error) {
		fakeUser := tester.TempDir()
		if err := os.MkdirAll(filepath.Join(fakeUser, ".gemini", "antigravity"), 0o755); err != nil {
			tester.Fatalf("mkdir home: %v", err)
		}
		env := discovery.EnvSnapshot{HomeDir: fakeUser}
		svc := service.New(service.Options{Env: &env, IncludeWSL: false})
		defer svc.Close()
		srv := NewServer(svc)

		initLine := `{"jsonrpc":"2.0","id":"init","method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"liyanlabs-runner","version":"1.0.0"}}}`
		notifLine := `{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`
		input := bytes.NewBufferString(initLine + "\n" + notifLine + "\n" + payload + newline)
		var output bytes.Buffer
		err := srv.Serve(context.Background(), input, &output)
		return output.String(), err
	}

	// Exact 1 MiB JSON payload + '\n' MUST succeed.
	outLF, err := runWithPayload(buildPaddedPing(maxFrameBytes), "\n")
	if err != nil {
		tester.Fatalf("expected exact 1 MiB payload + LF to succeed, got err=%v", err)
	}
	if !strings.Contains(outLF, `"id":"req-cap"`) {
		tester.Fatalf("expected response for exact 1 MiB LF frame, got %s", outLF)
	}

	// Exact 1 MiB JSON payload + '\r\n' MUST succeed.
	outCRLF, err := runWithPayload(buildPaddedPing(maxFrameBytes), "\r\n")
	if err != nil {
		tester.Fatalf("expected exact 1 MiB payload + CRLF to succeed, got err=%v", err)
	}
	if !strings.Contains(outCRLF, `"id":"req-cap"`) {
		tester.Fatalf("expected response for exact 1 MiB CRLF frame, got %s", outCRLF)
	}

	// 1 MiB + 1 JSON payload + '\n' MUST fail with ErrUnavailable.
	if _, err := runWithPayload(buildPaddedPing(maxFrameBytes+1), "\n"); err == nil {
		tester.Fatalf("expected 1 MiB + 1 payload + LF to fail")
	}

	// 1 MiB + 1 JSON payload + '\r\n' MUST fail with ErrUnavailable.
	if _, err := runWithPayload(buildPaddedPing(maxFrameBytes+1), "\r\n"); err == nil {
		tester.Fatalf("expected 1 MiB + 1 payload + CRLF to fail")
	}
}
