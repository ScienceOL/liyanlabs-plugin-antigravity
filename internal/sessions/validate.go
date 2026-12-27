package sessions

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const maxConversationIDLength = 128

// ValidateConversationID enforces strict safe identifier rules for Antigravity
// conversation/thread IDs before any filesystem or daemon lookup.
func ValidateConversationID(id string) error {
	if id == "" {
		return errors.New("invalid threadId: empty identifier")
	}
	if len(id) > maxConversationIDLength {
		return fmt.Errorf("invalid threadId: exceeds maximum length (%d)", maxConversationIDLength)
	}
	if id == "." || id == ".." || id[0] == '.' || strings.Contains(id, "..") {
		return errors.New("invalid threadId: path traversal sequence not allowed")
	}
	for idx := 0; idx < len(id); idx++ {
		ch := id[idx]
		valid := (ch >= 'a' && ch <= 'z') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') ||
			ch == '.' || ch == '_' || ch == '-'
		if !valid {
			return errors.New("invalid threadId: contains disallowed characters")
		}
	}
	return nil
}

func containedPath(baseDir string, elems ...string) (string, error) {
	if strings.TrimSpace(baseDir) == "" {
		return "", errors.New("base directory is required")
	}
	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, 1+len(elems))
	parts = append(parts, absBase)
	parts = append(parts, elems...)
	absTarget, err := filepath.Abs(filepath.Join(parts...))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return "", err
	}
	if rel == "" || rel == "." || rel == ".." ||
		strings.HasPrefix(rel, ".."+string(filepath.Separator)) ||
		filepath.IsAbs(rel) || filepath.VolumeName(rel) != "" {
		return "", errors.New("resolved path escapes base directory")
	}
	return absTarget, nil
}
