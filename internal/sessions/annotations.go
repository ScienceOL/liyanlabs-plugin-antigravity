package sessions

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Annotation struct {
	Title            string
	Archived         *bool
	Pinned           *bool
	Starred          *bool
	PermissionPreset string
}

func LoadAnnotations(homeDir string) map[string]Annotation {
	result := map[string]Annotation{}
	annDir := filepath.Join(homeDir, "annotations")
	entries, err := os.ReadDir(annDir)
	if err != nil {
		return result
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".pbtxt") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		if ValidateConversationID(id) != nil {
			continue
		}
		path, pathErr := containedPath(annDir, entry.Name())
		if pathErr != nil {
			continue
		}
		ann, ok := ReadAnnotationFile(path)
		if ok {
			result[id] = ann
		}
	}
	return result
}

func AnnotationPath(homeDir string, conversationID string) (string, error) {
	if err := ValidateConversationID(conversationID); err != nil {
		return "", err
	}
	return containedPath(filepath.Join(homeDir, "annotations"), conversationID+".pbtxt")
}

func ReadAnnotation(homeDir string, conversationID string) (Annotation, bool) {
	path, err := AnnotationPath(homeDir, conversationID)
	if err != nil {
		return Annotation{}, false
	}
	return ReadAnnotationFile(path)
}

func ReadAnnotationFile(path string) (Annotation, bool) {
	file, err := os.Open(path)
	if err != nil {
		return Annotation{}, false
	}
	defer file.Close()

	var ann Annotation
	found := false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 16<<10), 256<<10)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		colonIdx := strings.IndexByte(line, ':')
		if colonIdx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:colonIdx])
		val := strings.TrimSpace(line[colonIdx+1:])
		switch key {
		case "title":
			ann.Title = unquotePbtxtString(val)
			found = true
		case "archived":
			if b, ok := parsePbtxtBool(val); ok {
				ann.Archived = &b
				found = true
			}
		case "pinned":
			if b, ok := parsePbtxtBool(val); ok {
				ann.Pinned = &b
				found = true
			}
		case "starred":
			if b, ok := parsePbtxtBool(val); ok {
				ann.Starred = &b
				found = true
			}
		case "permission_preset":
			ann.PermissionPreset = unquotePbtxtString(val)
			found = true
		}
	}
	return ann, found
}

func unquotePbtxtString(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		if unquoted, err := strconv.Unquote(trimmed); err == nil {
			return unquoted
		}
		return trimmed[1 : len(trimmed)-1]
	}
	return trimmed
}

func parsePbtxtBool(raw string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1":
		return true, true
	case "false", "0":
		return false, true
	default:
		return false, false
	}
}
