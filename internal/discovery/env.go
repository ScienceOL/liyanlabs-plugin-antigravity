package discovery

import (
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
)

type EnvSnapshot struct {
	HomeDir            string
	AntigravityHomeEnv string
	Path               string
	AppData            string
	LocalAppData       string
	TempDir            string
	Extra              map[string]string
}

func ResolveEnvironment() EnvSnapshot {
	snapshot := EnvSnapshot{
		Extra: map[string]string{},
	}
	snapshot.HomeDir = resolveUserHome()
	hydratePlatformEnvironment(&snapshot)
	if envHome := strings.TrimSpace(os.Getenv("ANTIGRAVITY_HOME")); envHome != "" {
		snapshot.AntigravityHomeEnv = envHome
	}
	if envPath := strings.TrimSpace(os.Getenv("PATH")); envPath != "" {
		snapshot.Path = mergePathLists(envPath, snapshot.Path)
	}
	if snapshot.TempDir == "" {
		snapshot.TempDir = os.TempDir()
	}
	return snapshot
}

func (snapshot EnvSnapshot) ChildEnv() []string {
	envMap := map[string]string{}
	for _, rawEntry := range os.Environ() {
		sepIdx := strings.IndexByte(rawEntry, '=')
		if sepIdx <= 0 {
			continue
		}
		key := rawEntry[:sepIdx]
		val := rawEntry[sepIdx+1:]
		if key == "LIYANLABS_PROVIDER_BOOTSTRAP_FD" {
			continue
		}
		envMap[normalizeEnvKey(key)] = key + "=" + val
	}
	setIfPresent := func(key string, val string) {
		if strings.TrimSpace(val) == "" {
			return
		}
		envMap[normalizeEnvKey(key)] = key + "=" + val
	}
	for key, val := range snapshot.Extra {
		setIfPresent(key, val)
	}
	if runtime.GOOS == "windows" {
		setIfPresent("USERPROFILE", snapshot.HomeDir)
		setIfPresent("APPDATA", snapshot.AppData)
		setIfPresent("LOCALAPPDATA", snapshot.LocalAppData)
		setIfPresent("TEMP", snapshot.TempDir)
		setIfPresent("TMP", snapshot.TempDir)
	} else {
		setIfPresent("HOME", snapshot.HomeDir)
		setIfPresent("TMPDIR", snapshot.TempDir)
	}
	setIfPresent("PATH", snapshot.Path)
	result := make([]string, 0, len(envMap))
	for _, pair := range envMap {
		result = append(result, pair)
	}
	return result
}

func (snapshot EnvSnapshot) ExpandHome(rawPath string) string {
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" {
		return ""
	}
	if trimmed == "~" && snapshot.HomeDir != "" {
		return snapshot.HomeDir
	}
	if (strings.HasPrefix(trimmed, "~/") || strings.HasPrefix(trimmed, `~\`)) && snapshot.HomeDir != "" {
		return filepath.Join(snapshot.HomeDir, trimmed[2:])
	}
	return trimmed
}

func resolveUserHome() string {
	if currentUser, err := user.Current(); err == nil && strings.TrimSpace(currentUser.HomeDir) != "" {
		return filepath.Clean(currentUser.HomeDir)
	}
	if homeDir, err := os.UserHomeDir(); err == nil && strings.TrimSpace(homeDir) != "" {
		return filepath.Clean(homeDir)
	}
	return ""
}

func normalizeEnvKey(key string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

func mergePathLists(lists ...string) string {
	seen := map[string]struct{}{}
	merged := make([]string, 0, 16)
	for _, list := range lists {
		for _, rawSegment := range filepath.SplitList(list) {
			segment := strings.TrimSpace(rawSegment)
			if segment == "" {
				continue
			}
			dedupKey := segment
			if runtime.GOOS == "windows" {
				dedupKey = strings.ToLower(segment)
			}
			if _, exists := seen[dedupKey]; exists {
				continue
			}
			seen[dedupKey] = struct{}{}
			merged = append(merged, segment)
		}
	}
	return strings.Join(merged, string(os.PathListSeparator))
}

func firstNonEmpty(values ...string) string {
	for _, val := range values {
		if trimmed := strings.TrimSpace(val); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
