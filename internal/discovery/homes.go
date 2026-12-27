package discovery

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type HomeKind string

const (
	HomeKindDefault  HomeKind = "default"
	HomeKindIDE      HomeKind = "ide"
	HomeKindInsiders HomeKind = "insiders"
	HomeKindCustom   HomeKind = "custom"
	HomeKindWSL      HomeKind = "wsl"
)

type Home struct {
	HomeID    string
	Label     string
	Kind      HomeKind
	Distro    string
	Path      string
	ConfigDir string
}

func DiscoverHomes(ctx context.Context, env EnvSnapshot, includeWSL bool) ([]Home, string) {
	homes := make([]Home, 0, 4)
	seenPaths := map[string]struct{}{}
	seenIDs := map[string]struct{}{}

	addHome := func(homeID string, label string, kind HomeKind, distro string, rawPath string, allowMissing bool) {
		expanded := env.ExpandHome(rawPath)
		if expanded == "" {
			return
		}
		cleaned := canonicalizePath(expanded)
		if !allowMissing && !isDirectoryOrSymlinkDir(cleaned) {
			return
		}
		dedupKey := pathDedupKey(cleaned)
		if _, exists := seenPaths[dedupKey]; exists {
			return
		}
		seenPaths[dedupKey] = struct{}{}
		id := uniqueHomeID(homeID, seenIDs)
		seenIDs[id] = struct{}{}
		homes = append(homes, Home{
			HomeID:    id,
			Label:     label,
			Kind:      kind,
			Distro:    distro,
			Path:      cleaned,
			ConfigDir: resolveConfigDir(cleaned, env.HomeDir),
		})
	}

	if strings.TrimSpace(env.AntigravityHomeEnv) != "" {
		addHome("default", "Antigravity (ENV)", HomeKindCustom, "", env.AntigravityHomeEnv, true)
	}

	if env.HomeDir != "" {
		geminiDir := filepath.Join(env.HomeDir, ".gemini")
		defaultPath := filepath.Join(geminiDir, "antigravity")
		idePath := filepath.Join(geminiDir, "antigravity-ide")
		insidersPath := filepath.Join(geminiDir, "antigravity-insiders")

		allowDefaultMissing := len(homes) == 0
		if isDirectoryOrSymlinkDir(defaultPath) || allowDefaultMissing {
			defaultID := "default"
			if len(homes) > 0 {
				defaultID = "hub"
			}
			addHome(defaultID, "Antigravity", HomeKindDefault, "", defaultPath, allowDefaultMissing)
		}
		if looksLikeAntigravityHome(idePath) || isDirectoryOrSymlinkDir(idePath) {
			addHome("ide", "Antigravity IDE", HomeKindIDE, "", idePath, false)
		}
		if looksLikeAntigravityHome(insidersPath) || isDirectoryOrSymlinkDir(insidersPath) {
			addHome("insiders", "Antigravity Insiders", HomeKindInsiders, "", insidersPath, false)
		}
	}

	if includeWSL {
		for _, wslHome := range DiscoverWSLHomes(ctx, env) {
			slug := sanitizeSlug(wslHome.Distro)
			label := "WSL · " + wslHome.Distro
			if wslHome.User != "" {
				label = label + " (" + wslHome.User + ")"
			}
			addHome("wsl:"+slug, label, HomeKindWSL, wslHome.Distro, wslHome.Path, false)
		}
	}

	defaultHomeID := ""
	if len(homes) > 0 {
		defaultHomeID = homes[0].HomeID
	}
	return homes, defaultHomeID
}

func resolveConfigDir(homePath string, userHome string) string {
	sibling := filepath.Join(filepath.Dir(homePath), "config")
	if isDirectoryOrSymlinkDir(sibling) {
		return sibling
	}
	if userHome != "" {
		fallback := filepath.Join(userHome, ".gemini", "config")
		if isDirectoryOrSymlinkDir(fallback) {
			return fallback
		}
	}
	return sibling
}

func looksLikeAntigravityHome(dirPath string) bool {
	if !isDirectoryOrSymlinkDir(dirPath) {
		return false
	}
	markers := []string{
		"conversation_summaries.db",
		"daemon",
		"brain",
		"annotations",
		"conversations",
		"antigravity_state.pbtxt",
	}
	for _, marker := range markers {
		if _, err := os.Stat(filepath.Join(dirPath, marker)); err == nil {
			return true
		}
	}
	return false
}

func isDirectoryOrSymlinkDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func canonicalizePath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil && resolved != "" {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(path)
}

func pathDedupKey(path string) string {
	cleaned := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

func sanitizeSlug(raw string) string {
	var builder strings.Builder
	lastDash := false
	for _, ch := range strings.ToLower(strings.TrimSpace(raw)) {
		isAlphaNum := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')
		if isAlphaNum {
			builder.WriteRune(ch)
			lastDash = false
			continue
		}
		if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.TrimRight(builder.String(), "-")
	if slug == "" {
		return "home"
	}
	return slug
}

func uniqueHomeID(candidate string, seen map[string]struct{}) string {
	if _, exists := seen[candidate]; !exists {
		return candidate
	}
	for suffix := 2; suffix < 1000; suffix++ {
		next := candidate + "-" + intToString(suffix)
		if _, exists := seen[next]; !exists {
			return next
		}
	}
	return candidate + "-extra"
}

func intToString(val int) string {
	if val == 0 {
		return "0"
	}
	digits := [20]byte{}
	pos := len(digits)
	for val > 0 {
		pos--
		digits[pos] = byte('0' + val%10)
		val /= 10
	}
	return string(digits[pos:])
}
