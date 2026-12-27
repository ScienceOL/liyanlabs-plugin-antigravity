package discovery

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/process"
)

type DaemonDescriptor struct {
	PID       int    `json:"pid"`
	HTTPSPort int    `json:"httpsPort"`
	HTTPPort  int    `json:"httpPort"`
	LSVersion string `json:"lsVersion"`
	CSRFToken string `json:"csrfToken"`
}

type DaemonEndpoint struct {
	PID          int
	HTTPPort     int
	HTTPSPort    int
	LSVersion    string
	CSRFToken    string
	Scheme       string
	Port         int
	Kind         string
	Reachable    bool
	FallbackUsed bool
}

func (endpoint DaemonEndpoint) BaseURL() string {
	if endpoint.Scheme == "" || endpoint.Port <= 0 {
		return ""
	}
	return fmt.Sprintf("%s://127.0.0.1:%d", endpoint.Scheme, endpoint.Port)
}

type DaemonProbeOptions struct {
	CheckPID func(int) bool
	Timeout  time.Duration
}

func DiscoverDaemon(ctx context.Context, homeDir string, opts DaemonProbeOptions) (DaemonEndpoint, bool) {
	daemonDir := filepath.Join(homeDir, "daemon")
	entries, err := os.ReadDir(daemonDir)
	if err != nil {
		return DaemonEndpoint{}, false
	}

	checkPID := opts.CheckPID
	if checkPID == nil {
		checkPID = process.IsPIDAlive
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 1200 * time.Millisecond
	}

	type candidate struct {
		path    string
		kind    string
		isHub   bool
		modTime time.Time
		desc    DaemonDescriptor
	}
	candidates := make([]candidate, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		lower := strings.ToLower(name)
		if !strings.HasSuffix(lower, ".json") {
			continue
		}
		var kind string
		var isHub bool
		switch {
		case strings.HasPrefix(lower, "hub_"):
			kind = "hub"
			isHub = true
		case strings.HasPrefix(lower, "ls_"):
			kind = "ls"
			isHub = false
		default:
			continue
		}
		fullPath := filepath.Join(daemonDir, name)
		raw, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			continue
		}
		var desc DaemonDescriptor
		if json.Unmarshal(raw, &desc) != nil {
			continue
		}
		if desc.PID <= 0 || (desc.HTTPPort <= 0 && desc.HTTPSPort <= 0) || strings.TrimSpace(desc.CSRFToken) == "" {
			continue
		}
		if !checkPID(desc.PID) {
			continue
		}
		var modTime time.Time
		if info, statErr := entry.Info(); statErr == nil {
			modTime = info.ModTime()
		}
		candidates = append(candidates, candidate{
			path:    fullPath,
			kind:    kind,
			isHub:   isHub,
			modTime: modTime,
			desc:    desc,
		})
	}

	sort.Slice(candidates, func(left int, right int) bool {
		if candidates[left].isHub != candidates[right].isHub {
			return candidates[left].isHub
		}
		if !candidates[left].modTime.Equal(candidates[right].modTime) {
			return candidates[left].modTime.After(candidates[right].modTime)
		}
		return candidates[left].path < candidates[right].path
	})

	httpClient := loopbackHTTPClient(timeout, false)
	httpsClient := loopbackHTTPClient(timeout, true)

	for _, cand := range candidates {
		if cand.desc.HTTPPort > 0 && probeHealthz(ctx, httpClient, "http", cand.desc.HTTPPort) {
			return DaemonEndpoint{
				PID:       cand.desc.PID,
				HTTPPort:  cand.desc.HTTPPort,
				HTTPSPort: cand.desc.HTTPSPort,
				LSVersion: strings.TrimSpace(cand.desc.LSVersion),
				CSRFToken: cand.desc.CSRFToken,
				Scheme:    "http",
				Port:      cand.desc.HTTPPort,
				Kind:      cand.kind,
				Reachable: true,
			}, true
		}
		if cand.desc.HTTPSPort > 0 && probeHealthz(ctx, httpsClient, "https", cand.desc.HTTPSPort) {
			return DaemonEndpoint{
				PID:          cand.desc.PID,
				HTTPPort:     cand.desc.HTTPPort,
				HTTPSPort:    cand.desc.HTTPSPort,
				LSVersion:    strings.TrimSpace(cand.desc.LSVersion),
				CSRFToken:    cand.desc.CSRFToken,
				Scheme:       "https",
				Port:         cand.desc.HTTPSPort,
				Kind:         cand.kind,
				Reachable:    true,
				FallbackUsed: true,
			}, true
		}
	}
	return DaemonEndpoint{}, false
}

func probeHealthz(ctx context.Context, client *http.Client, scheme string, port int) bool {
	url := fmt.Sprintf("%s://127.0.0.1:%d/healthz", scheme, port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func loopbackHTTPClient(timeout time.Duration, insecureTLS bool) *http.Client {
	transport := &http.Transport{
		Proxy:               nil,
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: timeout,
	}
	if insecureTLS {
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true, // Loopback 127.0.0.1 self-signed Antigravity daemon cert only.
		}
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
