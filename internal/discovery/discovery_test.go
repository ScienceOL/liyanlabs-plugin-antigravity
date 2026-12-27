package discovery

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestDiscoverHomesOrderAndOverride(tester *testing.T) {
	fakeUser := tester.TempDir()
	geminiDir := filepath.Join(fakeUser, ".gemini")
	hubDir := filepath.Join(geminiDir, "antigravity")
	ideDir := filepath.Join(geminiDir, "antigravity-ide")
	insidersDir := filepath.Join(geminiDir, "antigravity-insiders")
	customDir := filepath.Join(fakeUser, "custom-ag")
	for _, dir := range []string{hubDir, ideDir, insidersDir, customDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tester.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	env := EnvSnapshot{HomeDir: fakeUser}
	homes, defaultID := DiscoverHomes(context.Background(), env, false)
	if defaultID != "default" || len(homes) != 3 {
		tester.Fatalf("expected 3 homes with defaultID=default, got defaultID=%q homes=%+v", defaultID, homes)
	}
	if homes[0].Kind != HomeKindDefault || homes[1].Kind != HomeKindIDE || homes[2].Kind != HomeKindInsiders {
		tester.Fatalf("unexpected home kinds: %+v", homes)
	}

	env.AntigravityHomeEnv = customDir
	overrideHomes, overrideDefault := DiscoverHomes(context.Background(), env, false)
	if overrideDefault != "default" || len(overrideHomes) != 4 || overrideHomes[0].Path != canonicalizePath(customDir) {
		tester.Fatalf("expected ANTIGRAVITY_HOME override first, got default=%q homes=%+v", overrideDefault, overrideHomes)
	}
}

func TestLoadConfigAndProjects(tester *testing.T) {
	configDir := tester.TempDir()
	projectsDir := filepath.Join(configDir, "projects")
	if err := os.MkdirAll(projectsDir, 0o755); err != nil {
		tester.Fatalf("mkdir projects: %v", err)
	}
	configJSON := `{
	  "userSettings": {
	    "autoExecutionPolicy": "CASCADE_COMMANDS_AUTO_EXECUTION_AUTO",
	    "permissionPreset": "AGENT_PERMISSION_PRESET_AUTO",
	    "enableTerminalSandbox": true,
	    "gcpRegion": "global"
	  }
	}`
	if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(configJSON), 0o600); err != nil {
		tester.Fatalf("write config.json: %v", err)
	}
	projJSON := `{
	  "id": "proj-1",
	  "name": "LiyanLabs",
	  "isWorkspaceOnly": false,
	  "projectResources": {
	    "resources": [
	      {
	        "gitFolder": {
	          "folderUri": "file:///F:/Desktop/Code/Liyan",
	          "defaultBranch": "main"
	        }
	      }
	    ]
	  }
	}`
	if err := os.WriteFile(filepath.Join(projectsDir, "proj-1.json"), []byte(projJSON), 0o600); err != nil {
		tester.Fatalf("write proj-1.json: %v", err)
	}

	cfg := LoadConfig(configDir)
	if cfg.UserSettings.PermissionPreset != "AGENT_PERMISSION_PRESET_AUTO" ||
		cfg.UserSettings.EnableTerminalSandbox == nil || !*cfg.UserSettings.EnableTerminalSandbox ||
		cfg.UserSettings.GCPRegion != "global" {
		tester.Fatalf("unexpected user settings: %+v", cfg.UserSettings)
	}
	if len(cfg.Projects) != 1 || cfg.Projects[0].ID != "proj-1" || cfg.Projects[0].DefaultBranch != "main" {
		tester.Fatalf("unexpected projects: %+v", cfg.Projects)
	}
	if runtime.GOOS == "windows" {
		if cfg.Projects[0].WorkspacePath != `F:\Desktop\Code\Liyan` {
			tester.Fatalf("unexpected windows workspace path: %q", cfg.Projects[0].WorkspacePath)
		}
	} else if cfg.Projects[0].WorkspacePath != "F:/Desktop/Code/Liyan" {
		tester.Fatalf("unexpected workspace path: %q", cfg.Projects[0].WorkspacePath)
	}
}

func TestDiscoverDaemonPrefersLiveHTTPAndFallsBackToHTTPS(tester *testing.T) {
	homeDir := tester.TempDir()
	daemonDir := filepath.Join(homeDir, "daemon")
	if err := os.MkdirAll(daemonDir, 0o755); err != nil {
		tester.Fatalf("mkdir daemon: %v", err)
	}

	httpSrv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/healthz" {
			writer.WriteHeader(http.StatusOK)
			return
		}
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer httpSrv.Close()
	httpPort := httpSrv.Listener.Addr().(*net.TCPAddr).Port

	httpsSrv := httptest.NewTLSServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/healthz" {
			writer.WriteHeader(http.StatusOK)
			return
		}
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer httpsSrv.Close()
	httpsPort := httpsSrv.Listener.Addr().(*net.TCPAddr).Port

	writeDesc := func(name string, desc DaemonDescriptor) {
		raw, _ := json.Marshal(desc)
		if err := os.WriteFile(filepath.Join(daemonDir, name), raw, 0o600); err != nil {
			tester.Fatalf("write %s: %v", name, err)
		}
	}

	// Stale dead PID file should be ignored.
	writeDesc("hub_99999.json", DaemonDescriptor{PID: 99999, HTTPPort: 1, LSVersion: "2.40.0", CSRFToken: "dead-secret"})
	// Live HTTP daemon.
	writeDesc("hub_live.json", DaemonDescriptor{PID: os.Getpid(), HTTPPort: httpPort, HTTPSPort: httpsPort, LSVersion: "2.41.1", CSRFToken: "live-secret"})

	endpoint, ok := DiscoverDaemon(context.Background(), homeDir, DaemonProbeOptions{
		CheckPID: func(pid int) bool { return pid == os.Getpid() },
		Timeout:  time.Second,
	})
	if !ok || endpoint.Scheme != "http" || endpoint.Port != httpPort || endpoint.LSVersion != "2.41.1" {
		tester.Fatalf("unexpected live http endpoint: ok=%v endpoint=%+v", ok, endpoint)
	}

	// Remove HTTP port to force HTTPS fallback.
	writeDesc("hub_live.json", DaemonDescriptor{PID: os.Getpid(), HTTPPort: 0, HTTPSPort: httpsPort, LSVersion: "2.41.1", CSRFToken: "live-secret"})
	httpsEndpoint, ok := DiscoverDaemon(context.Background(), homeDir, DaemonProbeOptions{
		CheckPID: func(pid int) bool { return pid == os.Getpid() },
		Timeout:  time.Second,
	})
	if !ok || httpsEndpoint.Scheme != "https" || httpsEndpoint.Port != httpsPort || !httpsEndpoint.FallbackUsed {
		tester.Fatalf("unexpected live https fallback endpoint: ok=%v endpoint=%+v", ok, httpsEndpoint)
	}
}

func TestDiscoverDaemonRefusesHealthzRedirect(tester *testing.T) {
	homeDir := tester.TempDir()
	daemonDir := filepath.Join(homeDir, "daemon")
	if err := os.MkdirAll(daemonDir, 0o755); err != nil {
		tester.Fatalf("mkdir daemon: %v", err)
	}

	var targetHits atomic.Int32
	targetSrv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		targetHits.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	defer targetSrv.Close()

	redirectSrv := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		http.Redirect(writer, req, targetSrv.URL+"/healthz", http.StatusFound)
	}))
	defer redirectSrv.Close()
	redirectPort := redirectSrv.Listener.Addr().(*net.TCPAddr).Port

	descRaw, _ := json.Marshal(DaemonDescriptor{
		PID:       os.Getpid(),
		HTTPPort:  redirectPort,
		LSVersion: "2.41.1",
		CSRFToken: "tok",
	})
	if err := os.WriteFile(filepath.Join(daemonDir, "hub_redirect.json"), descRaw, 0o600); err != nil {
		tester.Fatalf("write descriptor: %v", err)
	}

	endpoint, ok := DiscoverDaemon(context.Background(), homeDir, DaemonProbeOptions{
		CheckPID: func(pid int) bool { return pid == os.Getpid() },
		Timeout:  time.Second,
	})
	if ok {
		tester.Fatalf("expected DiscoverDaemon to refuse 302 redirect on /healthz, got endpoint=%+v", endpoint)
	}
	if targetHits.Load() != 0 {
		tester.Fatalf("redirect target must never be contacted on /healthz, got %d hits", targetHits.Load())
	}
}

func TestFileURIRoundTrip(tester *testing.T) {
	if got := FileURIToPath("file:///Users/alice/my%20repo"); got != filepath.Clean("/Users/alice/my repo") {
		tester.Fatalf("unexpected posix path: %q", got)
	}
	if got := PathToFileURI("/Users/alice/my repo"); got != "file:///Users/alice/my%20repo" {
		tester.Fatalf("unexpected posix file URI: %q", got)
	}
	if got := PathToFileURI(`F:\Desktop\Code\Liyan`); got != "file:///F:/Desktop/Code/Liyan" {
		tester.Fatalf("unexpected windows file URI: %q", got)
	}
}
