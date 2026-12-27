package discovery

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type UserSettings struct {
	AutoExecutionPolicy   string `json:"autoExecutionPolicy,omitempty"`
	PermissionPreset      string `json:"permissionPreset,omitempty"`
	EnableTerminalSandbox *bool  `json:"enableTerminalSandbox,omitempty"`
	GCPRegion             string `json:"gcpRegion,omitempty"`
}

type ProjectInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	FolderURI       string `json:"folderUri,omitempty"`
	WorkspacePath   string `json:"workspacePath,omitempty"`
	DefaultBranch   string `json:"defaultBranch,omitempty"`
	IsWorkspaceOnly bool   `json:"isWorkspaceOnly,omitempty"`
	HasSidecar      bool   `json:"hasSidecar,omitempty"`
}

type ConfigSnapshot struct {
	UserSettings UserSettings
	Projects     []ProjectInfo
}

func LoadConfig(configDir string) ConfigSnapshot {
	snapshot := ConfigSnapshot{
		Projects: []ProjectInfo{},
	}
	if strings.TrimSpace(configDir) == "" {
		return snapshot
	}
	if raw, err := os.ReadFile(filepath.Join(configDir, "config.json")); err == nil {
		var doc struct {
			UserSettings UserSettings `json:"userSettings"`
		}
		if json.Unmarshal(raw, &doc) == nil {
			snapshot.UserSettings = doc.UserSettings
		}
	}
	projectsDir := filepath.Join(configDir, "projects")
	entries, err := os.ReadDir(projectsDir)
	if err != nil {
		return snapshot
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		raw, readErr := os.ReadFile(filepath.Join(projectsDir, entry.Name()))
		if readErr != nil {
			continue
		}
		var proj struct {
			ID               string `json:"id"`
			Name             string `json:"name"`
			IsWorkspaceOnly  bool   `json:"isWorkspaceOnly"`
			Sidecar          any    `json:"sidecar"`
			ProjectResources struct {
				Resources []struct {
					GitFolder *struct {
						FolderURI     string `json:"folderUri"`
						DefaultBranch string `json:"defaultBranch"`
					} `json:"gitFolder"`
				} `json:"resources"`
			} `json:"projectResources"`
		}
		if json.Unmarshal(raw, &proj) != nil || strings.TrimSpace(proj.ID) == "" {
			continue
		}
		info := ProjectInfo{
			ID:              strings.TrimSpace(proj.ID),
			Name:            strings.TrimSpace(proj.Name),
			IsWorkspaceOnly: proj.IsWorkspaceOnly,
			HasSidecar:      proj.Sidecar != nil,
		}
		for _, resource := range proj.ProjectResources.Resources {
			if resource.GitFolder != nil && strings.TrimSpace(resource.GitFolder.FolderURI) != "" {
				info.FolderURI = strings.TrimSpace(resource.GitFolder.FolderURI)
				info.WorkspacePath = FileURIToPath(info.FolderURI)
				info.DefaultBranch = strings.TrimSpace(resource.GitFolder.DefaultBranch)
				break
			}
		}
		if info.Name == "" {
			if info.WorkspacePath != "" {
				info.Name = filepath.Base(info.WorkspacePath)
			} else {
				info.Name = info.ID
			}
		}
		snapshot.Projects = append(snapshot.Projects, info)
	}
	sort.Slice(snapshot.Projects, func(left int, right int) bool {
		if strings.EqualFold(snapshot.Projects[left].Name, snapshot.Projects[right].Name) {
			return snapshot.Projects[left].ID < snapshot.Projects[right].ID
		}
		return strings.ToLower(snapshot.Projects[left].Name) < strings.ToLower(snapshot.Projects[right].Name)
	})
	return snapshot
}

func FileURIToPath(rawURI string) string {
	trimmed := strings.TrimSpace(rawURI)
	if trimmed == "" {
		return ""
	}
	if !strings.HasPrefix(strings.ToLower(trimmed), "file:") {
		return NormalizeWorkspacePath(trimmed)
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return NormalizeWorkspacePath(trimmed)
	}
	decoded, err := url.PathUnescape(parsed.Path)
	if err != nil {
		decoded = parsed.Path
	}
	if parsed.Host != "" && parsed.Host != "localhost" {
		if runtime.GOOS == "windows" {
			return NormalizeWorkspacePath(`\\` + parsed.Host + strings.ReplaceAll(decoded, "/", `\`))
		}
		return NormalizeWorkspacePath("//" + parsed.Host + decoded)
	}
	// Handle Windows drive letter URIs like file:///C:/Users/... or file:///f%3A/Desktop/...
	if len(decoded) >= 3 && decoded[0] == '/' && isASCIIAlpha(decoded[1]) && decoded[2] == ':' {
		decoded = decoded[1:]
		if runtime.GOOS == "windows" {
			return NormalizeWorkspacePath(filepath.FromSlash(decoded))
		}
		return decoded
	}
	return NormalizeWorkspacePath(decoded)
}

func PathToFileURI(rawPath string) string {
	trimmed := strings.TrimSpace(rawPath)
	if trimmed == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(trimmed), "file://") {
		return trimmed
	}
	slashed := strings.ReplaceAll(NormalizeWorkspacePath(trimmed), `\`, "/")
	if strings.HasPrefix(slashed, "//") {
		parts := strings.SplitN(strings.TrimPrefix(slashed, "//"), "/", 2)
		host := parts[0]
		rest := ""
		if len(parts) == 2 {
			rest = "/" + encodeURIPath(parts[1])
		}
		return "file://" + host + rest
	}
	if len(slashed) >= 2 && isASCIIAlpha(slashed[0]) && slashed[1] == ':' {
		return "file:///" + encodeURIPath(slashed)
	}
	if !strings.HasPrefix(slashed, "/") {
		slashed = "/" + slashed
	}
	return "file://" + encodeURIPath(slashed)
}

func encodeURIPath(slashed string) string {
	segments := strings.Split(slashed, "/")
	for idx, seg := range segments {
		if idx == 0 && len(seg) == 2 && isASCIIAlpha(seg[0]) && seg[1] == ':' {
			segments[idx] = seg
			continue
		}
		segments[idx] = url.PathEscape(seg)
	}
	return strings.Join(segments, "/")
}

func NormalizeWorkspacePath(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	trimmed = strings.TrimPrefix(trimmed, `\\?\`)
	if len(trimmed) >= 2 && isASCIIAlpha(trimmed[0]) && trimmed[1] == ':' {
		if runtime.GOOS == "windows" {
			return filepath.Clean(trimmed)
		}
		return trimmed
	}
	if strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, "/") {
		return filepath.Clean(trimmed)
	}
	return trimmed
}

func isASCIIAlpha(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}
