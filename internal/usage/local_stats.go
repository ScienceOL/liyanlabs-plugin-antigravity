package usage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/sessions"
)

type DailyBucket struct {
	Date   string `json:"date"`
	Tokens int64  `json:"tokens"`
}

type LocalStats struct {
	TotalThreads    int           `json:"totalThreads"`
	TotalTokens     int64         `json:"totalTokens"`
	InputTokens     int64         `json:"inputTokens"`
	OutputTokens    int64         `json:"outputTokens"`
	CacheReadTokens int64         `json:"cacheReadTokens"`
	PeakDayTokens   int64         `json:"peakDayTokens"`
	Daily           []DailyBucket `json:"daily"`
}

type statsCacheEntry struct {
	stats     LocalStats
	expiresAt time.Time
}

var (
	statsCacheMu sync.Mutex
	statsCache   = map[string]statsCacheEntry{}
)

func ComputeLocalStats(homeDir string, forceRefresh bool) LocalStats {
	return ComputeLocalStatsAt(homeDir, time.Now().UTC(), forceRefresh)
}

func ComputeLocalStatsAt(homeDir string, now time.Time, forceRefresh bool) LocalStats {
	cacheKey := filepath.Clean(homeDir) + "|" + now.UTC().Format("2006-01-02")
	if !forceRefresh {
		statsCacheMu.Lock()
		if cached, ok := statsCache[cacheKey]; ok && time.Now().Before(cached.expiresAt) {
			statsCacheMu.Unlock()
			return cached.stats
		}
		statsCacheMu.Unlock()
	}

	today := time.Date(now.UTC().Year(), now.UTC().Month(), now.UTC().Day(), 0, 0, 0, 0, time.UTC)
	const windowDays = 14
	dayKeys := make([]string, windowDays)
	dayTotals := make(map[string]int64, windowDays)
	for idx := 0; idx < windowDays; idx++ {
		day := today.AddDate(0, 0, -(windowDays-1)+idx).Format("2006-01-02")
		dayKeys[idx] = day
		dayTotals[day] = 0
	}

	stats := LocalStats{
		Daily: make([]DailyBucket, windowDays),
	}

	brainDir := filepath.Join(homeDir, "brain")
	entries, err := os.ReadDir(brainDir)
	if err == nil {
		for _, entry := range entries {
			if !entry.IsDir() || sessions.ValidateConversationID(entry.Name()) != nil {
				continue
			}
			transcriptPath, pathErr := sessions.TranscriptPath(homeDir, entry.Name())
			if pathErr != nil {
				continue
			}
			info, statErr := os.Stat(transcriptPath)
			if statErr != nil || info.IsDir() {
				continue
			}
			if accumulateTranscriptTokens(transcriptPath, info.ModTime().UTC(), dayTotals, &stats) {
				stats.TotalThreads++
			}
		}
	}

	var peak int64
	for idx, day := range dayKeys {
		tokens := dayTotals[day]
		stats.Daily[idx] = DailyBucket{Date: day, Tokens: tokens}
		if tokens > peak {
			peak = tokens
		}
	}
	stats.PeakDayTokens = peak

	statsCacheMu.Lock()
	statsCache[cacheKey] = statsCacheEntry{
		stats:     stats,
		expiresAt: time.Now().Add(20 * time.Second),
	}
	statsCacheMu.Unlock()
	return stats
}

func accumulateTranscriptTokens(path string, fallbackModTime time.Time, dayTotals map[string]int64, stats *LocalStats) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	type tokenLine struct {
		CreatedAt       string           `json:"created_at"`
		InputTokens     daemon.FlexInt64 `json:"input_tokens"`
		OutputTokens    daemon.FlexInt64 `json:"output_tokens"`
		CacheReadTokens daemon.FlexInt64 `json:"cache_read_tokens"`
	}
	fallbackDay := fallbackModTime.UTC().Format("2006-01-02")
	inWindow := false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 32<<10), 4<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || (!strings.Contains(line, "input_tokens") && !strings.Contains(line, "output_tokens")) {
			continue
		}
		var parsed tokenLine
		if json.Unmarshal([]byte(line), &parsed) != nil {
			continue
		}
		inTok := parsed.InputTokens.Int64()
		outTok := parsed.OutputTokens.Int64()
		cacheTok := parsed.CacheReadTokens.Int64()
		if inTok < 0 || outTok < 0 || cacheTok < 0 {
			continue
		}
		stepTotal := inTok + outTok
		if stepTotal <= 0 && cacheTok <= 0 {
			continue
		}
		dayKey := fallbackDay
		if ts, ok := sessions.ParseTimestamp(parsed.CreatedAt); ok {
			dayKey = ts.UTC().Format("2006-01-02")
		}
		if _, tracked := dayTotals[dayKey]; !tracked {
			continue
		}
		inWindow = true
		stats.InputTokens += inTok
		stats.OutputTokens += outTok
		stats.CacheReadTokens += cacheTok
		stats.TotalTokens += stepTotal
		dayTotals[dayKey] += stepTotal
	}
	return inWindow
}
