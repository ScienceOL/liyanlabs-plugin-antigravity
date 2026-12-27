package sessions

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestParseTimestampHandlesSQLiteFormatsAndRFC3339(tester *testing.T) {
	cases := []struct {
		input string
		ok    bool
		year  int
	}{
		{"2026-12-27 08:59:52.1649477+00:00", true, 2026},
		{"2026-12-27 08:59:52.164947+00:00", true, 2026},
		{"2026-12-27 08:59:52+00:00", true, 2026},
		{"2026-12-27T08:59:52.164947700Z", true, 2026},
		{"0001-01-01 00:00:00+00:00", false, 0},
		{"", false, 0},
	}
	for _, tc := range cases {
		parsed, ok := ParseTimestamp(tc.input)
		if ok != tc.ok {
			tester.Fatalf("ParseTimestamp(%q): got ok=%v want %v", tc.input, ok, tc.ok)
		}
		if ok && parsed.UTC().Year() != tc.year {
			tester.Fatalf("ParseTimestamp(%q): got year %d want %d", tc.input, parsed.Year(), tc.year)
		}
	}
}

func TestListSummariesAnnotationsAndTranscriptFallback(tester *testing.T) {
	homeDir := tester.TempDir()
	dbPath := filepath.Join(homeDir, "conversation_summaries.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath))
	if err != nil {
		tester.Fatalf("open fixture sqlite: %v", err)
	}
	schema := `CREATE TABLE conversation_summaries (
		conversation_id text PRIMARY KEY,
		title text NOT NULL DEFAULT '',
		preview text NOT NULL DEFAULT '',
		step_count integer NOT NULL DEFAULT 0,
		last_modified_time datetime NOT NULL,
		workspace_uris text NOT NULL,
		status text NOT NULL DEFAULT '',
		source text NOT NULL DEFAULT '',
		project_id text NOT NULL DEFAULT '',
		parent_conversation_id text NOT NULL DEFAULT '',
		nesting_depth integer NOT NULL DEFAULT 0,
		not_fully_idle numeric NOT NULL DEFAULT false,
		killed numeric NOT NULL DEFAULT false,
		last_user_input_time datetime NOT NULL
	);`
	if _, err := db.Exec(schema); err != nil {
		tester.Fatalf("create table: %v", err)
	}
	_, err = db.Exec(`INSERT INTO conversation_summaries VALUES
		('conv-top', 'Original Title', 'Initial preview', 42, '2026-12-27 08:59:52.1649477+00:00', '["file:///Users/dev/app"]', 'CASCADE_RUN_STATUS_IDLE', '', 'proj-1', '', 0, 0, 0, '2026-12-27 08:50:00+00:00'),
		('conv-sub', 'Subagent task', 'Child preview', 10, '2026-12-27 08:59:59+00:00', '[]', 'CASCADE_RUN_STATUS_IDLE', '', '', 'conv-top', 1, 0, 0, '0001-01-01 00:00:00+00:00');`)
	if err != nil {
		tester.Fatalf("insert rows: %v", err)
	}
	_ = db.Close()

	annDir := filepath.Join(homeDir, "annotations")
	if err := os.MkdirAll(annDir, 0o755); err != nil {
		tester.Fatalf("mkdir annotations: %v", err)
	}
	pbtxt := "title: \"Renamed via pbtxt\"\npinned: true\narchived: false\npermission_preset: \"AGENT_PERMISSION_PRESET_AUTO\"\n"
	if err := os.WriteFile(filepath.Join(annDir, "conv-top.pbtxt"), []byte(pbtxt), 0o600); err != nil {
		tester.Fatalf("write pbtxt: %v", err)
	}

	topOnly, err := ListSummaries(context.Background(), homeDir, false)
	if err != nil {
		tester.Fatalf("ListSummaries topOnly failed: %v", err)
	}
	if len(topOnly) != 1 || topOnly[0].ID != "conv-top" || topOnly[0].Title != "Renamed via pbtxt" || !topOnly[0].Pinned {
		tester.Fatalf("unexpected topOnly summaries: %+v", topOnly)
	}
	if len(topOnly[0].Workspaces) != 1 || topOnly[0].LastModifiedTime.IsZero() {
		tester.Fatalf("expected parsed workspace and timestamp: %+v", topOnly[0])
	}

	withSubs, err := ListSummaries(context.Background(), homeDir, true)
	if err != nil || len(withSubs) != 2 {
		tester.Fatalf("expected 2 summaries with subagents, got %d err=%v", len(withSubs), err)
	}

	tPath, err := TranscriptPath(homeDir, "conv-top")
	if err != nil {
		tester.Fatalf("TranscriptPath failed: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(tPath), 0o755); err != nil {
		tester.Fatalf("mkdir transcript dir: %v", err)
	}
	nowISO := time.Now().UTC().Format(time.RFC3339)
	jsonl := `{"step_index":0,"type":"USER_INPUT","created_at":"` + nowISO + `","content":"Inspect build"}` + "\n" +
		`{"step_index":1,"type":"PLANNER_RESPONSE","created_at":"` + nowISO + `","model":"gemini-3.6-flash","input_tokens":120,"output_tokens":45,"cache_read_tokens":30,"thinking":"Checking logs","response":"Build succeeded."}` + "\n"
	if err := os.WriteFile(tPath, []byte(jsonl), 0o600); err != nil {
		tester.Fatalf("write transcript: %v", err)
	}
	entries, err := ReadTranscript(homeDir, "conv-top")
	if err != nil || len(entries) != 2 || entries[1].InputTokens.Int64() != 120 || entries[1].Response != "Build succeeded." {
		tester.Fatalf("unexpected transcript entries: %+v err=%v", entries, err)
	}
}

func TestValidateConversationIDAndPathContainment(tester *testing.T) {
	validIDs := []string{
		"550e8400-e29b-41d4-a716-446655440000",
		"conv-top",
		"conv_1.2-beta",
		"A",
	}
	for _, id := range validIDs {
		if err := ValidateConversationID(id); err != nil {
			tester.Fatalf("expected valid ID %q, got err=%v", id, err)
		}
	}

	invalidIDs := []string{
		"",
		".",
		"..",
		".hidden",
		"a..b",
		"../secret",
		`..\secret`,
		"a/b",
		`a\b`,
		"C:secret",
		"foo:bar",
		"bad\x00id",
		"bad\nid",
		"bad id",
		strings.Repeat("a", maxConversationIDLength+1),
	}

	homeDir := tester.TempDir()
	// Place a decoy file outside annotations/ to verify traversal cannot read it.
	if err := os.WriteFile(filepath.Join(homeDir, "secret.pbtxt"), []byte("title: \"Leaked\"\n"), 0o600); err != nil {
		tester.Fatalf("write decoy secret: %v", err)
	}

	for _, bad := range invalidIDs {
		if err := ValidateConversationID(bad); err == nil {
			tester.Fatalf("expected ValidateConversationID(%q) to fail", bad)
		}
		if _, err := AnnotationPath(homeDir, bad); err == nil {
			tester.Fatalf("expected AnnotationPath(%q) to fail", bad)
		}
		if ann, ok := ReadAnnotation(homeDir, bad); ok {
			tester.Fatalf("expected ReadAnnotation(%q) to refuse traversal, got %+v", bad, ann)
		}
		if _, err := TranscriptPath(homeDir, bad); err == nil {
			tester.Fatalf("expected TranscriptPath(%q) to fail", bad)
		}
		if _, err := ReadTranscript(homeDir, bad); err == nil {
			tester.Fatalf("expected ReadTranscript(%q) to fail", bad)
		}
		if _, _, err := LookupSummary(context.Background(), homeDir, bad); err == nil {
			tester.Fatalf("expected LookupSummary(%q) to fail", bad)
		}
	}
}

func TestSQLiteReadOnlyDSNAndSpecialCharPaths(tester *testing.T) {
	cases := []struct {
		name string
		path string
		want string
	}{
		{
			name: "unix special chars",
			path: "/home/a#b/my dir/q?1%20/conversation_summaries.db",
			want: "file:///home/a%23b/my%20dir/q%3F1%2520/conversation_summaries.db?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)",
		},
		{
			name: "windows drive special chars",
			path: `C:\Users\a#b\my dir\q?1%\conversation_summaries.db`,
			want: "file:///C:/Users/a%23b/my%20dir/q%3F1%25/conversation_summaries.db?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)",
		},
		{
			name: "wsl unc path",
			path: `\\wsl.localhost\Ubuntu\home\user\.gemini\antigravity\conversation_summaries.db`,
			want: "file:////wsl.localhost/Ubuntu/home/user/.gemini/antigravity/conversation_summaries.db?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)",
		},
		{
			name: "unc path with special chars",
			path: `\\server\share #1\dir?name\conversation_summaries.db`,
			want: "file:////server/share%20%231/dir%3Fname/conversation_summaries.db?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(2000)",
		},
	}
	for _, tc := range cases {
		if got := sqliteReadOnlyDSN(tc.path); got != tc.want {
			tester.Fatalf("%s: sqliteReadOnlyDSN(%q)\ngot:  %s\nwant: %s", tc.name, tc.path, got, tc.want)
		}
	}

	// Verify modernc.org/sqlite rejects non-empty authority (file://wsl.localhost/...)
	// at URI parse time (SQLITE_ERROR = 1), whereas our empty-authority UNC URI
	// (file:////wsl.localhost/...) passes URI parsing and reaches the VFS open
	// (SQLITE_CANTOPEN = 14: unable to open database file).
	badAuthorityDB, err := sql.Open("sqlite", "file://wsl.localhost/Ubuntu/nonexistent.db?mode=ro")
	if err == nil {
		pingErr := badAuthorityDB.Ping()
		_ = badAuthorityDB.Close()
		if pingErr == nil || strings.Contains(strings.ToLower(pingErr.Error()), "unable to open database file") {
			tester.Fatalf("expected modernc.org/sqlite to reject file://wsl.localhost at URI parse time (not VFS open), got err=%v", pingErr)
		}
	}
	uncDB, err := sql.Open("sqlite", sqliteReadOnlyDSN(`\\wsl.localhost\Ubuntu\nonexistent\conversation_summaries.db`))
	if err == nil {
		pingErr := uncDB.Ping()
		_ = uncDB.Close()
		if pingErr == nil || !strings.Contains(strings.ToLower(pingErr.Error()), "unable to open database file") {
			tester.Fatalf("expected UNC DSN to pass SQLite URI parsing and reach VFS open (unable to open database file), got err=%v", pingErr)
		}
	}

	// Real filesystem SQLite read-only test with #, %, spaces (and ? on non-Windows).
	parentDir := tester.TempDir()
	specialDirName := "home #1 50% test"
	if runtime.GOOS != "windows" {
		specialDirName = "home #1?q 50% test"
	}
	homeDir := filepath.Join(parentDir, specialDirName)
	if err := os.MkdirAll(homeDir, 0o755); err != nil {
		tester.Fatalf("mkdir special dir: %v", err)
	}
	dbPath := filepath.Join(homeDir, "conversation_summaries.db")
	rwDB, err := sql.Open("sqlite", "file:"+encodeSQLiteURIPath(dbPath)+"?mode=rwc")
	if err != nil {
		tester.Fatalf("open rw sqlite: %v", err)
	}
	// Omit last_modified_time and include NULL nesting_depth to verify schema resilience.
	_, err = rwDB.Exec(`
		CREATE TABLE conversation_summaries (
			conversation_id TEXT PRIMARY KEY,
			title TEXT,
			nesting_depth INTEGER
		);
		INSERT INTO conversation_summaries VALUES ('conv-null-depth', 'Null Depth Thread', NULL);
		INSERT INTO conversation_summaries VALUES ('conv-zero-depth', 'Zero Depth Thread', 0);
		INSERT INTO conversation_summaries VALUES ('conv-child', 'Child Thread', 1);
	`)
	if err != nil {
		_ = rwDB.Close()
		tester.Fatalf("seed special db: %v", err)
	}
	_ = rwDB.Close()

	summaries, err := ListSummaries(context.Background(), homeDir, false)
	if err != nil {
		tester.Fatalf("ListSummaries on special path failed: %v", err)
	}
	if len(summaries) != 2 {
		tester.Fatalf("expected 2 top-level rows (nesting_depth 0 and NULL), got %+v", summaries)
	}

	// Ensure no truncated file (e.g. "home ") was created in parentDir.
	parentEntries, err := os.ReadDir(parentDir)
	if err != nil {
		tester.Fatalf("readdir parent: %v", err)
	}
	if len(parentEntries) != 1 || parentEntries[0].Name() != specialDirName {
		tester.Fatalf("unexpected files created in parent dir (fragment truncation bug?): %+v", parentEntries)
	}

	// Verify read-only mode rejects writes.
	roDB, err := OpenSummariesDBReadOnly(homeDir)
	if err != nil {
		tester.Fatalf("OpenSummariesDBReadOnly failed: %v", err)
	}
	defer roDB.Close()
	if _, writeErr := roDB.Exec(`INSERT INTO conversation_summaries VALUES ('conv-write', 'Should Fail', 0)`); writeErr == nil {
		tester.Fatalf("expected read-only SQLite connection to reject INSERT")
	}

	// Verify corrupt DB propagates readTableColumns error instead of silently returning empty slice.
	corruptHome := tester.TempDir()
	if err := os.WriteFile(filepath.Join(corruptHome, "conversation_summaries.db"), []byte("not a valid sqlite database"), 0o600); err != nil {
		tester.Fatalf("write corrupt db: %v", err)
	}
	if _, err := ListSummaries(context.Background(), corruptHome, false); err == nil {
		tester.Fatalf("expected ListSummaries to propagate error on corrupt sqlite file")
	}
}
