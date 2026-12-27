package service

import (
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/usage"
)

type CallContext struct {
	WorkspaceWorkdir string
}

type HomeStatusDTO struct {
	HomeID                string `json:"homeId"`
	Label                 string `json:"label"`
	Kind                  string `json:"kind"`
	Distro                string `json:"distro,omitempty"`
	Path                  string `json:"path"`
	Exists                bool   `json:"exists"`
	DaemonRunning         bool   `json:"daemonRunning"`
	DaemonKind            string `json:"daemonKind,omitempty"`
	LSVersion             string `json:"lsVersion,omitempty"`
	Scheme                string `json:"scheme,omitempty"`
	Port                  int    `json:"port,omitempty"`
	OfflineStoreAvailable bool   `json:"offlineStoreAvailable"`
	ThreadCount           int    `json:"threadCount"`
}

type OverviewDTO struct {
	Connected     bool                    `json:"connected"`
	DefaultHomeID string                  `json:"defaultHomeId"`
	Homes         []HomeStatusDTO         `json:"homes"`
	Projects      []discovery.ProjectInfo `json:"projects"`
	UserSettings  discovery.UserSettings  `json:"userSettings"`
	Summary       string                  `json:"summary,omitempty"`
}

type AccountStatusDTO struct {
	HomeID         string                 `json:"homeId"`
	DaemonRunning  bool                   `json:"daemonRunning"`
	LSVersion      string                 `json:"lsVersion,omitempty"`
	Account        usage.AccountIdentity  `json:"account"`
	BillingMode    usage.BillingMode      `json:"billingMode"`
	QuotaAvailable bool                   `json:"quotaAvailable"`
	Buckets        []usage.QuotaBucketDTO `json:"buckets"`
	PromptCredits  *usage.CreditsInfo     `json:"promptCredits,omitempty"`
	FlowCredits    *usage.CreditsInfo     `json:"flowCredits,omitempty"`
	PlanName       string                 `json:"planName,omitempty"`
	TeamsTier      string                 `json:"teamsTier,omitempty"`
	LocalStats     usage.LocalStats       `json:"localStats"`
	FetchedAt      string                 `json:"fetchedAt"`
	Warnings       []string               `json:"warnings,omitempty"`
}

type ThreadSummaryDTO struct {
	ID                   string   `json:"id"`
	HomeID               string   `json:"homeId"`
	Title                string   `json:"title"`
	Preview              string   `json:"preview,omitempty"`
	ProjectID            string   `json:"projectId,omitempty"`
	ProjectName          string   `json:"projectName,omitempty"`
	Workspace            string   `json:"workspace,omitempty"`
	Workspaces           []string `json:"workspaces,omitempty"`
	RunState             string   `json:"runState"`
	StepCount            int      `json:"stepCount,omitempty"`
	Archived             bool     `json:"archived"`
	Pinned               bool     `json:"pinned"`
	Starred              bool     `json:"starred,omitempty"`
	Tags                 []string `json:"tags,omitempty"`
	ParentConversationID string   `json:"parentConversationId,omitempty"`
	NestingDepth         int      `json:"nestingDepth,omitempty"`
	CreatedAt            string   `json:"createdAt,omitempty"`
	UpdatedAt            string   `json:"updatedAt,omitempty"`
	Source               string   `json:"source,omitempty"`
}

type ThreadsListDTO struct {
	HomeID        string                  `json:"homeId"`
	DaemonRunning bool                    `json:"daemonRunning"`
	Items         []ThreadSummaryDTO      `json:"items"`
	NextCursor    string                  `json:"nextCursor,omitempty"`
	Total         int                     `json:"total"`
	Projects      []discovery.ProjectInfo `json:"projects"`
	Workspaces    []string                `json:"workspaces"`
}

type ModelInfoDTO struct {
	ID                string   `json:"id"`
	Alias             string   `json:"alias,omitempty"`
	DisplayName       string   `json:"displayName"`
	Description       string   `json:"description,omitempty"`
	TagTitle          string   `json:"tagTitle,omitempty"`
	SupportsImages    bool     `json:"supportsImages,omitempty"`
	SupportsThinking  bool     `json:"supportsThinking,omitempty"`
	MaxTokens         int64    `json:"maxTokens,omitempty"`
	MaxOutputTokens   int64    `json:"maxOutputTokens,omitempty"`
	APIProvider       string   `json:"apiProvider,omitempty"`
	ModelProvider     string   `json:"modelProvider,omitempty"`
	RemainingFraction *float64 `json:"remainingFraction,omitempty"`
	ResetTime         string   `json:"resetTime,omitempty"`
	IsDefault         bool     `json:"isDefault,omitempty"`
}

type ModelsListDTO struct {
	HomeID        string         `json:"homeId"`
	DaemonRunning bool           `json:"daemonRunning"`
	DefaultModel  string         `json:"defaultModel,omitempty"`
	Models        []ModelInfoDTO `json:"models"`
}

type ContextUsageDTO struct {
	EstimatedTokensUsed  int64  `json:"estimatedTokensUsed,omitempty"`
	MaxContextTokens     int64  `json:"maxContextTokens,omitempty"`
	Model                string `json:"model,omitempty"`
	ModelDisplayName     string `json:"modelDisplayName,omitempty"`
	InputTokens          int64  `json:"inputTokens,omitempty"`
	OutputTokens         int64  `json:"outputTokens,omitempty"`
	ThinkingOutputTokens int64  `json:"thinkingOutputTokens,omitempty"`
	CacheReadTokens      int64  `json:"cacheReadTokens,omitempty"`
}

type ThreadItemDTO struct {
	ID        string `json:"id"`
	StepIndex int    `json:"stepIndex,omitempty"`
	Kind      string `json:"kind"`
	Status    string `json:"status,omitempty"`
	Title     string `json:"title,omitempty"`
	Text      string `json:"text,omitempty"`
	Summary   string `json:"summary,omitempty"`
	Command   string `json:"command,omitempty"`
	CWD       string `json:"cwd,omitempty"`
	ExitCode  *int   `json:"exitCode,omitempty"`
	Output    string `json:"output,omitempty"`
	FilePath  string `json:"filePath,omitempty"`
	Diff      string `json:"diff,omitempty"`
	Additions int    `json:"additions,omitempty"`
	Deletions int    `json:"deletions,omitempty"`
	Query     string `json:"query,omitempty"`
	Model     string `json:"model,omitempty"`
	CreatedAt string `json:"createdAt,omitempty"`
	Arguments any    `json:"arguments,omitempty"`
	Result    any    `json:"result,omitempty"`
}

type ThreadTurnDTO struct {
	ID        string          `json:"id"`
	Index     int             `json:"index"`
	Status    string          `json:"status"`
	CreatedAt string          `json:"createdAt,omitempty"`
	Model     string          `json:"model,omitempty"`
	Items     []ThreadItemDTO `json:"items"`
}

type ApprovalQuestionOptionDTO struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

type ApprovalQuestionDTO struct {
	ID            string                      `json:"id"`
	Header        string                      `json:"header,omitempty"`
	Question      string                      `json:"question"`
	IsMultiSelect bool                        `json:"isMultiSelect,omitempty"`
	Options       []ApprovalQuestionOptionDTO `json:"options,omitempty"`
}

type PendingApprovalDTO struct {
	ApprovalID        string                `json:"approvalId"`
	Kind              string                `json:"kind"`
	Supported         bool                  `json:"supported"`
	UnsupportedReason string                `json:"unsupportedReason,omitempty"`
	TrajectoryID      string                `json:"trajectoryId,omitempty"`
	StepIndex         int                   `json:"stepIndex"`
	Title             string                `json:"title"`
	Summary           string                `json:"summary,omitempty"`
	Command           string                `json:"command,omitempty"`
	CWD               string                `json:"cwd,omitempty"`
	FilePath          string                `json:"filePath,omitempty"`
	AbsolutePathURI   string                `json:"absolutePathUri,omitempty"`
	Diff              string                `json:"diff,omitempty"`
	Questions         []ApprovalQuestionDTO `json:"questions,omitempty"`
	AllowedDecisions  []string              `json:"allowedDecisions"`
	CreatedAt         string                `json:"createdAt,omitempty"`
}

type ThreadReadDTO struct {
	HomeID           string               `json:"homeId"`
	Thread           ThreadSummaryDTO     `json:"thread"`
	DaemonRunning    bool                 `json:"daemonRunning"`
	Source           string               `json:"source"`
	TrajectoryID     string               `json:"trajectoryId,omitempty"`
	Turns            []ThreadTurnDTO      `json:"turns"`
	TotalTurns       int                  `json:"totalTurns"`
	TurnOffset       int                  `json:"turnOffset"`
	HasMore          bool                 `json:"hasMore"`
	TotalSteps       int                  `json:"totalSteps"`
	ActiveTurnID     string               `json:"activeTurnId,omitempty"`
	PendingApprovals []PendingApprovalDTO `json:"pendingApprovals"`
	ContextUsage     *ContextUsageDTO     `json:"contextUsage,omitempty"`
	Cursor           int64                `json:"cursor"`
}

type PollEventDTO struct {
	Cursor    int64          `json:"cursor"`
	Type      string         `json:"type"`
	Status    string         `json:"status,omitempty"`
	StepIndex int            `json:"stepIndex,omitempty"`
	Item      *ThreadItemDTO `json:"item,omitempty"`
	Text      string         `json:"text,omitempty"`
	Timestamp string         `json:"timestamp,omitempty"`
}

type TurnPollDTO struct {
	HomeID           string               `json:"homeId"`
	ThreadID         string               `json:"threadId"`
	DaemonRunning    bool                 `json:"daemonRunning"`
	RunState         string               `json:"runState"`
	Active           bool                 `json:"active"`
	Cursor           int64                `json:"cursor"`
	Events           []PollEventDTO       `json:"events"`
	PendingApprovals []PendingApprovalDTO `json:"pendingApprovals"`
	ContextUsage     *ContextUsageDTO     `json:"contextUsage,omitempty"`
	Truncated        *bool                `json:"truncated,omitempty"`
	NeedsRefresh     bool                 `json:"needsRefresh,omitempty"`
	Error            string               `json:"error,omitempty"`
}

type TaskStatusDTO struct {
	HomeID               string               `json:"homeId"`
	ThreadID             string               `json:"threadId"`
	Title                string               `json:"title,omitempty"`
	DaemonRunning        bool                 `json:"daemonRunning"`
	RunState             string               `json:"runState"`
	Active               bool                 `json:"active"`
	StepCount            int                  `json:"stepCount"`
	PendingApprovalCount int                  `json:"pendingApprovalCount"`
	PendingApprovals     []PendingApprovalDTO `json:"pendingApprovals"`
	UpdatedAt            string               `json:"updatedAt,omitempty"`
	LastError            string               `json:"lastError,omitempty"`
}

type TurnStartResultDTO struct {
	HomeID    string `json:"homeId"`
	ThreadID  string `json:"threadId"`
	Title     string `json:"title,omitempty"`
	ProjectID string `json:"projectId,omitempty"`
	Workspace string `json:"workspace,omitempty"`
	Model     string `json:"model,omitempty"`
	RunState  string `json:"runState"`
	Accepted  bool   `json:"accepted"`
	Cursor    int64  `json:"cursor"`
}

type TurnCancelResultDTO struct {
	HomeID    string `json:"homeId"`
	ThreadID  string `json:"threadId"`
	Cancelled bool   `json:"cancelled"`
	RunState  string `json:"runState"`
}

type ApprovalRespondResultDTO struct {
	HomeID     string `json:"homeId"`
	ThreadID   string `json:"threadId"`
	ApprovalID string `json:"approvalId"`
	Kind       string `json:"kind"`
	Decision   string `json:"decision"`
	Handled    bool   `json:"handled"`
}

type ThreadManageResultDTO struct {
	HomeID   string `json:"homeId"`
	ThreadID string `json:"threadId"`
	Action   string `json:"action"`
	Title    string `json:"title,omitempty"`
	Archived bool   `json:"archived"`
	Pinned   bool   `json:"pinned"`
	Updated  bool   `json:"updated"`
}

type ThreadDeleteResultDTO struct {
	HomeID   string `json:"homeId"`
	ThreadID string `json:"threadId"`
	Deleted  bool   `json:"deleted"`
}
