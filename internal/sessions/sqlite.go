package sessions

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	_ "modernc.org/sqlite"
)

type SummaryRecord struct {
	ID                   string
	Title                string
	Preview              string
	StepCount            int
	LastModifiedTime     time.Time
	LastModifiedISO      string
	LastUserInputISO     string
	WorkspaceURIs        []string
	Workspaces           []string
	Status               string
	Source               string
	ProjectID            string
	ParentConversationID string
	NestingDepth         int
	NotFullyIdle         bool
	Killed               bool
	Archived             bool
	Pinned               bool
	Starred              bool
	PermissionPreset     string
}

func OpenSummariesDBReadOnly(homeDir string) (*sql.DB, error) {
	dbPath := filepath.Join(homeDir, "conversation_summaries.db")
	if _, err := os.Stat(dbPath); err != nil {
		return nil, err
	}
	return sql.Open("sqlite", sqliteReadOnlyDSN(dbPath))
}

func sqliteReadOnlyDSN(dbPath string) string {
	return "file:" + encodeSQLiteURIPath(dbPath) + "?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)"
}

func encodeSQLiteURIPath(dbPath string) string {
	raw := dbPath
	switch {
	case strings.HasPrefix(raw, `\\?\UNC\`) || strings.HasPrefix(raw, `\\?\unc\`):
		rest := strings.ReplaceAll(raw[len(`\\?\UNC\`):], `\`, `/`)
		return "////" + escapeURIPathSegments(strings.TrimLeft(rest, "/"))
	case strings.HasPrefix(raw, `\\?\`):
		raw = raw[len(`\\?\`):]
	}

	if strings.HasPrefix(raw, `\\`) || strings.HasPrefix(raw, `//`) {
		rest := strings.ReplaceAll(raw, `\`, `/`)
		return "////" + escapeURIPathSegments(strings.TrimLeft(rest, "/"))
	}

	if len(raw) >= 2 && isASCIIAlpha(raw[0]) && raw[1] == ':' {
		drive := raw[:2]
		rest := strings.ReplaceAll(raw[2:], `\`, `/`)
		escapedRest := escapeURIPathSegments(strings.TrimLeft(rest, "/"))
		if escapedRest == "" {
			return "///" + drive + "/"
		}
		return "///" + drive + "/" + escapedRest
	}

	if strings.HasPrefix(raw, "/") {
		return "///" + escapeURIPathSegments(strings.TrimLeft(raw, "/"))
	}

	return escapeURIPathSegments(strings.ReplaceAll(raw, `\`, `/`))
}

func escapeURIPathSegments(slashed string) string {
	if slashed == "" {
		return ""
	}
	parts := strings.Split(slashed, "/")
	for idx, part := range parts {
		parts[idx] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func isASCIIAlpha(ch byte) bool {
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z')
}

func ListSummaries(ctx context.Context, homeDir string, includeSubagents bool) ([]SummaryRecord, error) {
	annotations := LoadAnnotations(homeDir)
	db, err := OpenSummariesDBReadOnly(homeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []SummaryRecord{}, nil
		}
		return nil, err
	}
	defer db.Close()

	columns, err := readTableColumns(ctx, db, "conversation_summaries")
	if err != nil {
		return nil, err
	}
	if !columns["conversation_id"] {
		return []SummaryRecord{}, nil
	}

	colOrDefault := func(name string, fallback string) string {
		if columns[name] {
			return "COALESCE(" + name + ", " + fallback + ")"
		}
		return fallback
	}

	query := "SELECT " +
		"conversation_id, " +
		colOrDefault("title", `''`) + ", " +
		colOrDefault("preview", `''`) + ", " +
		colOrDefault("step_count", "0") + ", " +
		"CAST(" + colOrDefault("last_modified_time", `''`) + " AS TEXT), " +
		colOrDefault("workspace_uris", `'[]'`) + ", " +
		colOrDefault("status", `''`) + ", " +
		colOrDefault("source", `''`) + ", " +
		colOrDefault("project_id", `''`) + ", " +
		colOrDefault("parent_conversation_id", `''`) + ", " +
		colOrDefault("nesting_depth", "0") + ", " +
		colOrDefault("not_fully_idle", "0") + ", " +
		colOrDefault("killed", "0") + ", " +
		"CAST(" + colOrDefault("last_user_input_time", `''`) + " AS TEXT) " +
		"FROM conversation_summaries"
	if !includeSubagents && columns["nesting_depth"] {
		query += " WHERE (nesting_depth = 0 OR nesting_depth IS NULL)"
	}
	if columns["last_modified_time"] {
		query += " ORDER BY last_modified_time DESC, conversation_id DESC"
	} else {
		query += " ORDER BY conversation_id DESC"
	}

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := make([]SummaryRecord, 0, 64)
	for rows.Next() {
		rec, scanErr := scanSummaryRow(rows)
		if scanErr != nil {
			continue
		}
		applyAnnotation(&rec, annotations[rec.ID])
		records = append(records, rec)
	}
	return records, rows.Err()
}

func LookupSummary(ctx context.Context, homeDir string, conversationID string) (SummaryRecord, bool, error) {
	if err := ValidateConversationID(conversationID); err != nil {
		return SummaryRecord{}, false, err
	}
	db, err := OpenSummariesDBReadOnly(homeDir)
	if err != nil {
		if os.IsNotExist(err) {
			return SummaryRecord{}, false, nil
		}
		return SummaryRecord{}, false, err
	}
	defer db.Close()

	columns, err := readTableColumns(ctx, db, "conversation_summaries")
	if err != nil {
		return SummaryRecord{}, false, err
	}
	if !columns["conversation_id"] {
		return SummaryRecord{}, false, nil
	}
	colOrDefault := func(name string, fallback string) string {
		if columns[name] {
			return "COALESCE(" + name + ", " + fallback + ")"
		}
		return fallback
	}
	query := "SELECT " +
		"conversation_id, " +
		colOrDefault("title", `''`) + ", " +
		colOrDefault("preview", `''`) + ", " +
		colOrDefault("step_count", "0") + ", " +
		"CAST(" + colOrDefault("last_modified_time", `''`) + " AS TEXT), " +
		colOrDefault("workspace_uris", `'[]'`) + ", " +
		colOrDefault("status", `''`) + ", " +
		colOrDefault("source", `''`) + ", " +
		colOrDefault("project_id", `''`) + ", " +
		colOrDefault("parent_conversation_id", `''`) + ", " +
		colOrDefault("nesting_depth", "0") + ", " +
		colOrDefault("not_fully_idle", "0") + ", " +
		colOrDefault("killed", "0") + ", " +
		"CAST(" + colOrDefault("last_user_input_time", `''`) + " AS TEXT) " +
		"FROM conversation_summaries WHERE conversation_id = ? LIMIT 1"
	rows, err := db.QueryContext(ctx, query, conversationID)
	if err != nil {
		return SummaryRecord{}, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return SummaryRecord{}, false, rows.Err()
	}
	rec, scanErr := scanSummaryRow(rows)
	if scanErr != nil {
		return SummaryRecord{}, false, scanErr
	}
	if err := rows.Err(); err != nil {
		return SummaryRecord{}, false, err
	}
	if ann, ok := ReadAnnotation(homeDir, conversationID); ok {
		applyAnnotation(&rec, ann)
	}
	return rec, true, nil
}

func scanSummaryRow(rows *sql.Rows) (SummaryRecord, error) {
	var (
		rec             SummaryRecord
		lastModifiedRaw string
		workspaceURIRaw string
		notFullyIdleRaw any
		killedRaw       any
		lastUserRaw     string
	)
	err := rows.Scan(
		&rec.ID,
		&rec.Title,
		&rec.Preview,
		&rec.StepCount,
		&lastModifiedRaw,
		&workspaceURIRaw,
		&rec.Status,
		&rec.Source,
		&rec.ProjectID,
		&rec.ParentConversationID,
		&rec.NestingDepth,
		&notFullyIdleRaw,
		&killedRaw,
		&lastUserRaw,
	)
	if err != nil {
		return SummaryRecord{}, err
	}
	rec.NotFullyIdle = scanFlexibleBool(notFullyIdleRaw)
	rec.Killed = scanFlexibleBool(killedRaw)
	if parsed, ok := ParseTimestamp(lastModifiedRaw); ok {
		rec.LastModifiedTime = parsed
		rec.LastModifiedISO = parsed.UTC().Format(time.RFC3339)
	}
	if parsed, ok := ParseTimestamp(lastUserRaw); ok {
		rec.LastUserInputISO = parsed.UTC().Format(time.RFC3339)
	}
	rec.WorkspaceURIs = parseWorkspaceURIs(workspaceURIRaw)
	rec.Workspaces = make([]string, 0, len(rec.WorkspaceURIs))
	for _, uri := range rec.WorkspaceURIs {
		if converted := discovery.FileURIToPath(uri); converted != "" {
			rec.Workspaces = append(rec.Workspaces, converted)
		}
	}
	return rec, nil
}

func applyAnnotation(rec *SummaryRecord, ann Annotation) {
	if strings.TrimSpace(ann.Title) != "" {
		rec.Title = strings.TrimSpace(ann.Title)
	}
	if ann.Archived != nil {
		rec.Archived = *ann.Archived
	}
	if ann.Pinned != nil {
		rec.Pinned = *ann.Pinned
	}
	if ann.Starred != nil {
		rec.Starred = *ann.Starred
	}
	if ann.PermissionPreset != "" {
		rec.PermissionPreset = ann.PermissionPreset
	}
}

func ParseTimestamp(raw string) (time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.HasPrefix(trimmed, "0001-01-01") {
		return time.Time{}, false
	}
	layouts := []string{
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		time.RFC3339Nano,
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			if parsed.Year() <= 1 {
				return time.Time{}, false
			}
			return parsed.UTC(), true
		}
	}
	return time.Time{}, false
}

func parseWorkspaceURIs(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" || trimmed == "null" {
		return nil
	}
	var uris []string
	if json.Unmarshal([]byte(trimmed), &uris) == nil {
		cleaned := make([]string, 0, len(uris))
		for _, uri := range uris {
			if s := strings.TrimSpace(uri); s != "" {
				cleaned = append(cleaned, s)
			}
		}
		return cleaned
	}
	return nil
}

func scanFlexibleBool(raw any) bool {
	switch typed := raw.(type) {
	case bool:
		return typed
	case int64:
		return typed != 0
	case float64:
		return typed != 0
	case string:
		lower := strings.ToLower(strings.TrimSpace(typed))
		return lower == "1" || lower == "true"
	case []byte:
		lower := strings.ToLower(strings.TrimSpace(string(typed)))
		return lower == "1" || lower == "true"
	default:
		return false
	}
}

func readTableColumns(ctx context.Context, db *sql.DB, tableName string) (map[string]bool, error) {
	columns := map[string]bool{}
	rows, err := db.QueryContext(ctx, "PRAGMA table_info("+tableName+")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			cid       int
			name      string
			colType   string
			notNull   int
			dfltValue sql.NullString
			pk        int
		)
		if scanErr := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); scanErr != nil {
			return nil, scanErr
		}
		columns[strings.ToLower(name)] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return columns, nil
}
