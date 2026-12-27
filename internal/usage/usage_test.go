package usage

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
)

func TestSynthesizeAccountGCPPaygoNeverFakesZeroQuota(tester *testing.T) {
	auth := &daemon.GetAuthStatusResponse{
		AuthResult: daemon.AuthResult{
			HasValidAuth: true,
			IsGcpTos:     true,
			ProjectID:    "gcp-proj-1",
			Location:     "global",
		},
	}
	codeAssist := &daemon.GetLoadCodeAssistResponse{
		Response: daemon.LoadCodeAssistBody{
			CurrentTier: &daemon.TierInfo{
				ID:         "agy-business-paygo-tier",
				Name:       "Agent Platform",
				UsesGcpTos: true,
			},
		},
	}
	zero := daemon.FlexInt64(0)
	userStatus := &daemon.GetUserStatusResponse{
		UserStatus: daemon.UserStatus{
			Name:  "Alice",
			Email: "alice@example.com",
			PlanStatus: &daemon.PlanStatus{
				PlanInfo: &daemon.PlanInfo{
					PlanName:             "Pro",
					TeamsTier:            "TEAMS_TIER_PRO",
					MonthlyPromptCredits: &zero,
					MonthlyFlowCredits:   &zero,
				},
				AvailablePromptCredits: &zero,
				AvailableFlowCredits:   &zero,
			},
		},
	}
	quota := &daemon.RetrieveUserQuotaSummaryResponse{}
	models := &daemon.GetCascadeModelConfigDataResponse{
		ClientModelConfigs: []daemon.ClientModelConfig{
			{Label: "Gemini Carbon", ModelID: "gemini-4-carbon-medium", QuotaInfo: &daemon.ModelQuotaInfo{}},
		},
	}

	result := SynthesizeAccount(auth, codeAssist, userStatus, quota, models)
	if result.QuotaAvailable {
		tester.Fatalf("expected quotaAvailable=false for empty GCP PAYG buckets")
	}
	if result.BillingMode != BillingModeGCPPaygo {
		tester.Fatalf("expected billingMode=gcp_paygo, got %q", result.BillingMode)
	}
	if len(result.Buckets) != 0 {
		tester.Fatalf("expected 0 quota buckets, got %+v", result.Buckets)
	}
	if result.PromptCredits != nil || result.FlowCredits != nil {
		tester.Fatalf("expected nil credits when monthly/available credits are 0 on PAYG, got prompt=%+v flow=%+v", result.PromptCredits, result.FlowCredits)
	}
}

func TestSynthesizeAccountSubscriptionBuckets(tester *testing.T) {
	rem := 0.65
	quota := &daemon.RetrieveUserQuotaSummaryResponse{}
	quota.Response.Buckets = []daemon.QuotaBucket{
		{
			BucketID:          "pro-5h",
			DisplayName:       "5-hour quota",
			Window:            "5h",
			RemainingFraction: &rem,
			ResetTime:         "2026-12-27T12:00:00Z",
		},
	}
	avail := daemon.FlexInt64(420)
	monthly := daemon.FlexInt64(500)
	userStatus := &daemon.GetUserStatusResponse{
		UserStatus: daemon.UserStatus{
			Email: "bob@example.com",
			PlanStatus: &daemon.PlanStatus{
				PlanInfo:               &daemon.PlanInfo{PlanName: "Pro", MonthlyPromptCredits: &monthly},
				AvailablePromptCredits: &avail,
			},
		},
	}

	result := SynthesizeAccount(nil, nil, userStatus, quota, nil)
	if !result.QuotaAvailable || result.BillingMode != BillingModeSubscription {
		tester.Fatalf("expected subscription with quotaAvailable=true, got %+v", result)
	}
	if len(result.Buckets) != 1 || result.Buckets[0].UsedPercent == nil || *result.Buckets[0].UsedPercent != 35 {
		tester.Fatalf("expected 35%% used on 0.65 remainingFraction, got %+v", result.Buckets)
	}
	if result.PromptCredits == nil || result.PromptCredits.Available == nil || *result.PromptCredits.Available != 420 {
		tester.Fatalf("expected available prompt credits 420, got %+v", result.PromptCredits)
	}
}

func TestComputeLocalStats14Days(tester *testing.T) {
	homeDir := tester.TempDir()
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)
	day1 := now.AddDate(0, 0, -2).Format("2006-01-02")
	day2 := now.Format("2006-01-02")

	writeLog := func(convID string, content string) {
		p := filepath.Join(homeDir, "brain", convID, ".system_generated", "logs", "transcript_full.jsonl")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			tester.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			tester.Fatalf("write: %v", err)
		}
	}
	writeLog("c1", `{"type":"PLANNER_RESPONSE","created_at":"`+day1+`T10:00:00Z","input_tokens":1000,"output_tokens":200,"cache_read_tokens":500}`+"\n")
	writeLog("c2", `{"type":"PLANNER_RESPONSE","created_at":"`+day2+`T11:00:00Z","input_tokens":"2500","output_tokens":"500","cache_read_tokens":"100"}`+"\n")

	stats := ComputeLocalStatsAt(homeDir, now, true)
	if stats.TotalThreads != 2 || stats.InputTokens != 3500 || stats.OutputTokens != 700 || stats.CacheReadTokens != 600 || stats.TotalTokens != 4200 {
		tester.Fatalf("unexpected local stats totals: %+v", stats)
	}
	if len(stats.Daily) != 14 || stats.PeakDayTokens != 3000 {
		tester.Fatalf("unexpected daily buckets or peak: len=%d peak=%d", len(stats.Daily), stats.PeakDayTokens)
	}
}

func TestSynthesizeAccountRejectsInvalidRemainingFraction(tester *testing.T) {
	neg := -0.5
	over := 1.25
	nan := math.NaN()
	posInf := math.Inf(1)
	negInf := math.Inf(-1)

	quota := &daemon.RetrieveUserQuotaSummaryResponse{}
	quota.Response.Buckets = []daemon.QuotaBucket{
		{BucketID: "neg", RemainingFraction: &neg},
		{BucketID: "over", RemainingFraction: &over},
		{BucketID: "nan", RemainingFraction: &nan},
		{BucketID: "pinf", RemainingFraction: &posInf},
		{BucketID: "ninf", RemainingFraction: &negInf},
	}
	models := &daemon.GetCascadeModelConfigDataResponse{
		ClientModelConfigs: []daemon.ClientModelConfig{
			{Label: "Bad", ModelID: "bad", QuotaInfo: &daemon.ModelQuotaInfo{RemainingFraction: &neg}},
		},
	}

	result := SynthesizeAccount(nil, nil, nil, quota, models)
	if result.QuotaAvailable {
		tester.Fatalf("expected invalid/out-of-range RemainingFraction not to mark QuotaAvailable=true: %+v", result)
	}
	for _, bucket := range result.Buckets {
		if bucket.RemainingFraction != nil || bucket.UsedPercent != nil {
			tester.Fatalf("expected out-of-range bucket %q to keep nil fraction/usedPercent, got %+v", bucket.BucketID, bucket)
		}
	}
}

func TestComputeLocalStatsWindowAndNegativeRejection(tester *testing.T) {
	homeDir := tester.TempDir()
	now := time.Date(2026, 12, 27, 15, 0, 0, 0, time.UTC)
	recentDay := now.AddDate(0, 0, -1).Format("2006-01-02")
	oldDay := now.AddDate(0, 0, -30).Format("2006-01-02")

	writeLog := func(convID string, content string) {
		p := filepath.Join(homeDir, "brain", convID, ".system_generated", "logs", "transcript_full.jsonl")
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			tester.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			tester.Fatalf("write: %v", err)
		}
	}
	writeLog("old-thread", `{"type":"PLANNER_RESPONSE","created_at":"`+oldDay+`T10:00:00Z","input_tokens":9000,"output_tokens":1000}`+"\n")
	writeLog("recent-thread",
		`{"type":"PLANNER_RESPONSE","created_at":"`+recentDay+`T10:00:00Z","input_tokens":400,"output_tokens":100,"cache_read_tokens":50}`+"\n"+
			`{"type":"PLANNER_RESPONSE","created_at":"`+recentDay+`T11:00:00Z","input_tokens":-200,"output_tokens":100}`+"\n",
	)

	stats := ComputeLocalStatsAt(homeDir, now, true)
	if stats.TotalThreads != 1 {
		tester.Fatalf("expected only 1 thread in 14-day window, got %d", stats.TotalThreads)
	}
	if stats.TotalTokens != 500 || stats.InputTokens != 400 || stats.OutputTokens != 100 || stats.CacheReadTokens != 50 {
		tester.Fatalf("expected negative and out-of-window tokens excluded, got %+v", stats)
	}
	var dailySum int64
	for _, bucket := range stats.Daily {
		dailySum += bucket.Tokens
	}
	if dailySum != stats.TotalTokens {
		tester.Fatalf("expected daily sum (%d) == TotalTokens (%d)", dailySum, stats.TotalTokens)
	}
}
