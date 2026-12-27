package usage

import (
	"math"
	"strings"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
)

type BillingMode string

const (
	BillingModeGCPPaygo     BillingMode = "gcp_paygo"
	BillingModeSubscription BillingMode = "subscription"
	BillingModeCredits      BillingMode = "credits"
	BillingModeUnknown      BillingMode = "unknown"
)

type AccountIdentity struct {
	Email        string `json:"email,omitempty"`
	Name         string `json:"name,omitempty"`
	TierName     string `json:"tierName,omitempty"`
	TierID       string `json:"tierId,omitempty"`
	ProjectID    string `json:"projectId,omitempty"`
	Location     string `json:"location,omitempty"`
	UsesGcpTos   bool   `json:"usesGcpTos,omitempty"`
	HasValidAuth bool   `json:"hasValidAuth"`
}

type CreditsInfo struct {
	Available *int64 `json:"available,omitempty"`
	Monthly   *int64 `json:"monthly,omitempty"`
}

type QuotaBucketDTO struct {
	BucketID          string   `json:"bucketId"`
	DisplayName       string   `json:"displayName"`
	Description       string   `json:"description,omitempty"`
	Window            string   `json:"window,omitempty"`
	RemainingFraction *float64 `json:"remainingFraction,omitempty"`
	UsedPercent       *float64 `json:"usedPercent,omitempty"`
	RemainingAmount   string   `json:"remainingAmount,omitempty"`
	Disabled          bool     `json:"disabled,omitempty"`
	ResetTime         string   `json:"resetTime,omitempty"`
}

type SynthesizedAccount struct {
	Account        AccountIdentity  `json:"account"`
	BillingMode    BillingMode      `json:"billingMode"`
	QuotaAvailable bool             `json:"quotaAvailable"`
	Buckets        []QuotaBucketDTO `json:"buckets"`
	PromptCredits  *CreditsInfo     `json:"promptCredits,omitempty"`
	FlowCredits    *CreditsInfo     `json:"flowCredits,omitempty"`
	PlanName       string           `json:"planName,omitempty"`
	TeamsTier      string           `json:"teamsTier,omitempty"`
}

func SynthesizeAccount(
	auth *daemon.GetAuthStatusResponse,
	codeAssist *daemon.GetLoadCodeAssistResponse,
	userStatus *daemon.GetUserStatusResponse,
	quota *daemon.RetrieveUserQuotaSummaryResponse,
	modelConfig *daemon.GetCascadeModelConfigDataResponse,
) SynthesizedAccount {
	out := SynthesizedAccount{
		BillingMode: BillingModeUnknown,
		Buckets:     []QuotaBucketDTO{},
	}

	if auth != nil {
		out.Account.HasValidAuth = auth.AuthResult.HasValidAuth
		out.Account.UsesGcpTos = auth.AuthResult.IsGcpTos
		out.Account.ProjectID = strings.TrimSpace(auth.AuthResult.ProjectID)
		out.Account.Location = strings.TrimSpace(auth.AuthResult.Location)
	}
	if codeAssist != nil {
		if out.Account.ProjectID == "" {
			out.Account.ProjectID = strings.TrimSpace(codeAssist.Response.CloudAICompanionProject)
		}
		tier := codeAssist.Response.CurrentTier
		if tier == nil {
			tier = codeAssist.Response.PaidTier
		}
		if tier != nil {
			out.Account.TierID = strings.TrimSpace(tier.ID)
			out.Account.TierName = strings.TrimSpace(tier.Name)
			if tier.UsesGcpTos {
				out.Account.UsesGcpTos = true
			}
		}
	}
	if userStatus != nil {
		us := userStatus.UserStatus
		out.Account.Name = strings.TrimSpace(us.Name)
		out.Account.Email = strings.TrimSpace(us.Email)
		if us.UserTier != nil {
			if out.Account.TierID == "" {
				out.Account.TierID = strings.TrimSpace(us.UserTier.ID)
			}
			if out.Account.TierName == "" {
				out.Account.TierName = strings.TrimSpace(us.UserTier.Name)
			}
			if us.UserTier.UsesGcpTos {
				out.Account.UsesGcpTos = true
			}
		}
		if us.PlanStatus != nil {
			ps := us.PlanStatus
			if ps.PlanInfo != nil {
				out.PlanName = strings.TrimSpace(ps.PlanInfo.PlanName)
				out.TeamsTier = strings.TrimSpace(ps.PlanInfo.TeamsTier)
			}
			out.PromptCredits = extractCredits(ps.AvailablePromptCredits, planMonthlyPrompt(ps.PlanInfo))
			out.FlowCredits = extractCredits(ps.AvailableFlowCredits, planMonthlyFlow(ps.PlanInfo))
		}
	}

	if quota != nil && len(quota.Response.Buckets) > 0 {
		for idx, bucket := range quota.Response.Buckets {
			dto := QuotaBucketDTO{
				BucketID:        strings.TrimSpace(bucket.BucketID),
				DisplayName:     strings.TrimSpace(bucket.DisplayName),
				Description:     strings.TrimSpace(bucket.Description),
				Window:          strings.TrimSpace(bucket.Window),
				RemainingAmount: strings.TrimSpace(bucket.RemainingAmount),
				Disabled:        bucket.Disabled,
				ResetTime:       strings.TrimSpace(bucket.ResetTime),
			}
			if dto.BucketID == "" {
				dto.BucketID = "bucket-" + intToString(idx+1)
			}
			if dto.DisplayName == "" {
				dto.DisplayName = dto.BucketID
			}
			if fraction, ok := validRemainingFraction(bucket.RemainingFraction); ok {
				used := math.Round((1-fraction)*1000) / 10
				dto.RemainingFraction = &fraction
				dto.UsedPercent = &used
				out.QuotaAvailable = true
			} else if dto.RemainingAmount != "" {
				out.QuotaAvailable = true
			}
			out.Buckets = append(out.Buckets, dto)
		}
	}

	// Check if model configs provide meaningful per-model quota fractions when top-level buckets are absent.
	hasModelQuota := false
	if modelConfig != nil {
		for _, cfg := range modelConfig.ClientModelConfigs {
			if cfg.QuotaInfo != nil {
				if _, ok := validRemainingFraction(cfg.QuotaInfo.RemainingFraction); ok {
					hasModelQuota = true
					break
				}
			}
		}
	}
	if !out.QuotaAvailable && hasModelQuota {
		out.QuotaAvailable = true
	}

	out.BillingMode = resolveBillingMode(out)
	return out
}

func resolveBillingMode(acc SynthesizedAccount) BillingMode {
	lowerTierID := strings.ToLower(acc.Account.TierID)
	lowerTierName := strings.ToLower(acc.Account.TierName)
	if strings.Contains(lowerTierID, "paygo") ||
		strings.Contains(lowerTierName, "paygo") ||
		(acc.Account.UsesGcpTos && !acc.QuotaAvailable && acc.PromptCredits == nil && acc.FlowCredits == nil) {
		return BillingModeGCPPaygo
	}
	if acc.QuotaAvailable {
		return BillingModeSubscription
	}
	if acc.PromptCredits != nil || acc.FlowCredits != nil {
		return BillingModeCredits
	}
	if acc.Account.UsesGcpTos {
		return BillingModeGCPPaygo
	}
	if acc.PlanName != "" || acc.TeamsTier != "" || acc.Account.TierName != "" {
		return BillingModeSubscription
	}
	return BillingModeUnknown
}

func extractCredits(avail *daemon.FlexInt64, monthly *daemon.FlexInt64) *CreditsInfo {
	var availPtr *int64
	var monthlyPtr *int64
	if avail != nil {
		v := avail.Int64()
		if v > 0 || (v == 0 && monthly != nil && monthly.Int64() > 0) {
			availPtr = &v
		}
	}
	if monthly != nil {
		v := monthly.Int64()
		if v > 0 {
			monthlyPtr = &v
		}
	}
	if availPtr == nil && monthlyPtr == nil {
		return nil
	}
	return &CreditsInfo{
		Available: availPtr,
		Monthly:   monthlyPtr,
	}
}

func validRemainingFraction(ptr *float64) (float64, bool) {
	if ptr == nil {
		return 0, false
	}
	val := *ptr
	if math.IsNaN(val) || math.IsInf(val, 0) || val < 0 || val > 1 {
		return 0, false
	}
	return val, true
}

func planMonthlyPrompt(info *daemon.PlanInfo) *daemon.FlexInt64 {
	if info == nil {
		return nil
	}
	return info.MonthlyPromptCredits
}

func planMonthlyFlow(info *daemon.PlanInfo) *daemon.FlexInt64 {
	if info == nil {
		return nil
	}
	return info.MonthlyFlowCredits
}

func intToString(val int) string {
	if val == 0 {
		return "0"
	}
	var digits [20]byte
	pos := len(digits)
	for val > 0 {
		pos--
		digits[pos] = byte('0' + val%10)
		val /= 10
	}
	return string(digits[pos:])
}
