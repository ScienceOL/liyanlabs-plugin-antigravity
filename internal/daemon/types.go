package daemon

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"strings"
)

// FlexInt64 decodes proto3 JSON int64 fields encoded as either strings ("123") or numbers (123).
type FlexInt64 int64

func (value *FlexInt64) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*value = 0
		return nil
	}
	if trimmed[0] == '"' {
		var strVal string
		if err := json.Unmarshal(trimmed, &strVal); err != nil {
			return err
		}
		strVal = strings.TrimSpace(strVal)
		if strVal == "" {
			return errors.New("invalid int64: empty string")
		}
		parsed, err := strconv.ParseInt(strVal, 10, 64)
		if err != nil {
			floatVal, floatErr := strconv.ParseFloat(strVal, 64)
			if floatErr != nil {
				return err
			}
			if math.IsNaN(floatVal) || math.IsInf(floatVal, 0) || floatVal < math.MinInt64 || floatVal >= 9223372036854775808.0 || math.Trunc(floatVal) != floatVal {
				return errors.New("invalid int64: non-finite or out-of-range value")
			}
			*value = FlexInt64(int64(floatVal))
			return nil
		}
		*value = FlexInt64(parsed)
		return nil
	}
	var intVal int64
	if err := json.Unmarshal(trimmed, &intVal); err == nil {
		*value = FlexInt64(intVal)
		return nil
	}
	var floatVal float64
	if err := json.Unmarshal(trimmed, &floatVal); err != nil {
		return err
	}
	if math.IsNaN(floatVal) || math.IsInf(floatVal, 0) || floatVal < math.MinInt64 || floatVal >= 9223372036854775808.0 || math.Trunc(floatVal) != floatVal {
		return errors.New("invalid int64: non-finite or out-of-range value")
	}
	*value = FlexInt64(int64(floatVal))
	return nil
}

func (value FlexInt64) Int64() int64 {
	return int64(value)
}

type ListConversationsRequest struct {
	PageSize        int    `json:"pageSize,omitempty"`
	IncludeArchived bool   `json:"includeArchived,omitempty"`
	PageToken       string `json:"pageToken,omitempty"`
}

type ConversationMetadata struct {
	CreateTime           string   `json:"createTime,omitempty"`
	ProjectID            string   `json:"projectId,omitempty"`
	EnvironmentID        string   `json:"environmentId,omitempty"`
	ParentConversationID string   `json:"parentConversationId,omitempty"`
	RootConversationID   string   `json:"rootConversationId,omitempty"`
	Tags                 []string `json:"tags,omitempty"`
}

type ConversationAnnotations struct {
	Title               string   `json:"title,omitempty"`
	Tags                []string `json:"tags,omitempty"`
	Archived            *bool    `json:"archived,omitempty"`
	Pinned              *bool    `json:"pinned,omitempty"`
	Starred             *bool    `json:"starred,omitempty"`
	ConversationGroupID string   `json:"conversationGroupId,omitempty"`
}

type ConversationState struct {
	Summary    string `json:"summary,omitempty"`
	RunState   string `json:"runState,omitempty"`
	UpdateTime string `json:"updateTime,omitempty"`
}

type Conversation struct {
	ID          string                  `json:"id"`
	Metadata    ConversationMetadata    `json:"metadata"`
	Annotations ConversationAnnotations `json:"annotations"`
	State       ConversationState       `json:"state"`
}

type ListConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	NextPageToken string         `json:"nextPageToken,omitempty"`
}

type PromptPart struct {
	Text string `json:"text"`
}

type CreateConversationRequest struct {
	ProjectID     string       `json:"projectId,omitempty"`
	EnvironmentID string       `json:"environmentId,omitempty"`
	Title         string       `json:"title,omitempty"`
	Tags          []string     `json:"tags,omitempty"`
	Model         string       `json:"model,omitempty"`
	Prompt        []PromptPart `json:"prompt,omitempty"`
}

type CreateConversationResponse struct {
	Conversation Conversation `json:"conversation"`
}

type UpdateConversationRequest struct {
	ConversationID string                  `json:"conversationId"`
	Annotations    ConversationAnnotations `json:"annotations"`
}

type DeleteConversationRequest struct {
	ConversationID string `json:"conversationId"`
}

type AuthResult struct {
	HasValidAuth bool   `json:"hasValidAuth"`
	IsGcpTos     bool   `json:"isGcpTos"`
	ProjectID    string `json:"projectId"`
	Location     string `json:"location"`
	Unified      bool   `json:"unified"`
}

type GetAuthStatusResponse struct {
	AuthResult AuthResult `json:"authResult"`
}

type TierInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	UsesGcpTos  bool   `json:"usesGcpTos"`
}

type LoadCodeAssistBody struct {
	CurrentTier             *TierInfo `json:"currentTier,omitempty"`
	PaidTier                *TierInfo `json:"paidTier,omitempty"`
	CloudAICompanionProject string    `json:"cloudaicompanionProject,omitempty"`
}

type GetLoadCodeAssistResponse struct {
	Response LoadCodeAssistBody `json:"response"`
}

type PlanInfo struct {
	TeamsTier            string     `json:"teamsTier,omitempty"`
	PlanName             string     `json:"planName,omitempty"`
	MonthlyPromptCredits *FlexInt64 `json:"monthlyPromptCredits,omitempty"`
	MonthlyFlowCredits   *FlexInt64 `json:"monthlyFlowCredits,omitempty"`
}

type PlanStatus struct {
	PlanInfo               *PlanInfo  `json:"planInfo,omitempty"`
	AvailablePromptCredits *FlexInt64 `json:"availablePromptCredits,omitempty"`
	AvailableFlowCredits   *FlexInt64 `json:"availableFlowCredits,omitempty"`
}

type UserStatus struct {
	Name       string      `json:"name,omitempty"`
	Email      string      `json:"email,omitempty"`
	PlanStatus *PlanStatus `json:"planStatus,omitempty"`
	UserTier   *TierInfo   `json:"userTier,omitempty"`
}

type GetUserStatusResponse struct {
	UserStatus UserStatus `json:"userStatus"`
}

type ModelOrAlias struct {
	Model string `json:"model,omitempty"`
	Alias string `json:"alias,omitempty"`
}

type ModelQuotaInfo struct {
	RemainingFraction *float64 `json:"remainingFraction,omitempty"`
	ResetTime         string   `json:"resetTime,omitempty"`
}

type ClientModelConfig struct {
	Label          string          `json:"label"`
	ModelOrAlias   ModelOrAlias    `json:"modelOrAlias"`
	SupportsImages bool            `json:"supportsImages"`
	Description    string          `json:"description,omitempty"`
	QuotaInfo      *ModelQuotaInfo `json:"quotaInfo,omitempty"`
	TagTitle       string          `json:"tagTitle,omitempty"`
	ModelID        string          `json:"modelId,omitempty"`
}

type DefaultOverrideModelConfig struct {
	ModelOrAlias ModelOrAlias `json:"modelOrAlias"`
}

type GetCascadeModelConfigDataResponse struct {
	ClientModelConfigs         []ClientModelConfig         `json:"clientModelConfigs"`
	DefaultOverrideModelConfig *DefaultOverrideModelConfig `json:"defaultOverrideModelConfig,omitempty"`
}

type AvailableModelEntry struct {
	DisplayName      string    `json:"displayName,omitempty"`
	SupportsImages   bool      `json:"supportsImages"`
	SupportsThinking bool      `json:"supportsThinking"`
	MaxTokens        FlexInt64 `json:"maxTokens,omitempty"`
	MaxOutputTokens  FlexInt64 `json:"maxOutputTokens,omitempty"`
	Description      string    `json:"description,omitempty"`
	Model            string    `json:"model,omitempty"`
	APIProvider      string    `json:"apiProvider,omitempty"`
	ModelProvider    string    `json:"modelProvider,omitempty"`
	TagTitle         string    `json:"tagTitle,omitempty"`
}

type GetAvailableModelsResponse struct {
	Response struct {
		Models map[string]AvailableModelEntry `json:"models"`
	} `json:"response"`
}

type QuotaBucket struct {
	BucketID          string   `json:"bucketId,omitempty"`
	DisplayName       string   `json:"displayName,omitempty"`
	Description       string   `json:"description,omitempty"`
	Window            string   `json:"window,omitempty"`
	RemainingFraction *float64 `json:"remainingFraction,omitempty"`
	RemainingAmount   string   `json:"remainingAmount,omitempty"`
	Disabled          bool     `json:"disabled,omitempty"`
	ResetTime         string   `json:"resetTime,omitempty"`
}

type RetrieveUserQuotaSummaryResponse struct {
	Response struct {
		Buckets             []QuotaBucket   `json:"buckets,omitempty"`
		Groups              json.RawMessage `json:"groups,omitempty"`
		Description         string          `json:"description,omitempty"`
		ModelAvailabilities json.RawMessage `json:"modelAvailabilities,omitempty"`
		BankedResets        json.RawMessage `json:"bankedResets,omitempty"`
	} `json:"response"`
	OverageInfo        json.RawMessage `json:"overageInfo,omitempty"`
	FromBusinessAiCode bool            `json:"fromBusinessAiCode,omitempty"`
}

type GetCascadeTrajectoryStepsRequest struct {
	CascadeID           string `json:"cascadeId"`
	StepOffset          int    `json:"stepOffset"`
	TrajectoryVerbosity string `json:"trajectoryVerbosity"`
}

type SourceTrajectoryStepInfo struct {
	TrajectoryID string `json:"trajectoryId,omitempty"`
	StepIndex    int    `json:"stepIndex,omitempty"`
	CascadeID    string `json:"cascadeId,omitempty"`
}

type ModelUsage struct {
	Model                string    `json:"model,omitempty"`
	InputTokens          FlexInt64 `json:"inputTokens,omitempty"`
	OutputTokens         FlexInt64 `json:"outputTokens,omitempty"`
	ThinkingOutputTokens FlexInt64 `json:"thinkingOutputTokens,omitempty"`
	ResponseOutputTokens FlexInt64 `json:"responseOutputTokens,omitempty"`
	CacheReadTokens      FlexInt64 `json:"cacheReadTokens,omitempty"`
}

type StepToolCallMeta struct {
	ID            string `json:"id,omitempty"`
	Name          string `json:"name,omitempty"`
	ArgumentsJSON string `json:"argumentsJson,omitempty"`
}

type StepMetadata struct {
	CreatedAt                string                    `json:"createdAt,omitempty"`
	StartedAt                string                    `json:"startedAt,omitempty"`
	CompletedAt              string                    `json:"completedAt,omitempty"`
	Source                   string                    `json:"source,omitempty"`
	GeneratorModel           string                    `json:"generatorModel,omitempty"`
	ModelUsage               *ModelUsage               `json:"modelUsage,omitempty"`
	ToolCall                 *StepToolCallMeta         `json:"toolCall,omitempty"`
	SourceTrajectoryStepInfo *SourceTrajectoryStepInfo `json:"sourceTrajectoryStepInfo,omitempty"`
}

type StepUserInput struct {
	Items []PromptPart `json:"items,omitempty"`
}

type PlannerToolCall struct {
	ID            string `json:"id,omitempty"`
	Name          string `json:"name,omitempty"`
	ArgumentsJSON string `json:"argumentsJson,omitempty"`
}

type StepPlannerResponse struct {
	Thinking         string            `json:"thinking,omitempty"`
	Response         string            `json:"response,omitempty"`
	ModifiedResponse string            `json:"modifiedResponse,omitempty"`
	ToolCalls        []PlannerToolCall `json:"toolCalls,omitempty"`
	StopReason       string            `json:"stopReason,omitempty"`
	MessageID        string            `json:"messageId,omitempty"`
}

type StepRunCommand struct {
	CommandLine         string `json:"commandLine,omitempty"`
	ProposedCommandLine string `json:"proposedCommandLine,omitempty"`
	CWD                 string `json:"cwd,omitempty"`
	ExitCode            *int   `json:"exitCode,omitempty"`
	ShellName           string `json:"shellName,omitempty"`
	CombinedOutput      *struct {
		Full string `json:"full,omitempty"`
	} `json:"combinedOutput,omitempty"`
}

type StepViewFile struct {
	AbsolutePathURI string `json:"absolutePathUri,omitempty"`
	StartLine       int    `json:"startLine,omitempty"`
	EndLine         int    `json:"endLine,omitempty"`
	NumLines        int    `json:"numLines,omitempty"`
	NumBytes        int    `json:"numBytes,omitempty"`
}

type UnifiedDiffLine struct {
	Text string `json:"text,omitempty"`
	Type string `json:"type,omitempty"`
}

func (line *UnifiedDiffLine) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		return json.Unmarshal(trimmed, &line.Text)
	}
	type alias UnifiedDiffLine
	var obj alias
	if err := json.Unmarshal(trimmed, &obj); err != nil {
		return err
	}
	*line = UnifiedDiffLine(obj)
	return nil
}

type StepCodeAction struct {
	ActionSpec *struct {
		Command *struct {
			IsEdit      bool   `json:"isEdit,omitempty"`
			Instruction string `json:"instruction,omitempty"`
			File        *struct {
				AbsoluteURI string `json:"absoluteUri,omitempty"`
				Path        string `json:"path,omitempty"`
			} `json:"file,omitempty"`
		} `json:"command,omitempty"`
	} `json:"actionSpec,omitempty"`
	ActionResult *struct {
		Edit *struct {
			AbsoluteURI string `json:"absoluteUri,omitempty"`
			CreateFile  bool   `json:"createFile,omitempty"`
			Diff        *struct {
				UnifiedDiff *struct {
					Lines []UnifiedDiffLine `json:"lines,omitempty"`
				} `json:"unifiedDiff,omitempty"`
			} `json:"diff,omitempty"`
		} `json:"edit,omitempty"`
	} `json:"actionResult,omitempty"`
	DiffStats *struct {
		Additions int `json:"additions,omitempty"`
		Deletions int `json:"deletions,omitempty"`
	} `json:"diffStats,omitempty"`
}

type StepSearchWeb struct {
	Query   string          `json:"query,omitempty"`
	Summary string          `json:"summary,omitempty"`
	Results json.RawMessage `json:"results,omitempty"`
}

type StepAskQuestion struct {
	Questions []AskQuestionItem `json:"questions,omitempty"`
}

type AskQuestionOption struct {
	ID          string `json:"id,omitempty"`
	Label       string `json:"label,omitempty"`
	Text        string `json:"text,omitempty"`
	Description string `json:"description,omitempty"`
}

type AskQuestionItem struct {
	ID            string              `json:"id,omitempty"`
	Header        string              `json:"header,omitempty"`
	Question      string              `json:"question,omitempty"`
	IsMultiSelect bool                `json:"isMultiSelect,omitempty"`
	Options       []AskQuestionOption `json:"options,omitempty"`
}

type StepRenderTitleFile struct {
	URI        string    `json:"uri,omitempty"`
	StartLine  int       `json:"startLine,omitempty"`
	EndLine    int       `json:"endLine,omitempty"`
	TotalLines int       `json:"totalLines,omitempty"`
	TotalBytes FlexInt64 `json:"totalBytes,omitempty"`
}

type StepRenderTitleAgent struct {
	ConversationID string `json:"conversationId,omitempty"`
	Title          string `json:"title,omitempty"`
	Subtitle       string `json:"subtitle,omitempty"`
}

type StepRenderTitlePart struct {
	Text  string                `json:"text,omitempty"`
	File  *StepRenderTitleFile  `json:"file,omitempty"`
	Agent *StepRenderTitleAgent `json:"agent,omitempty"`
}

type StepRenderTerminalBlock struct {
	Command  string `json:"command,omitempty"`
	CWD      string `json:"cwd,omitempty"`
	ExitCode *int   `json:"exitCode,omitempty"`
	Output   string `json:"output,omitempty"`
}

type StepRenderContentBlock struct {
	Markdown string                   `json:"markdown,omitempty"`
	Terminal *StepRenderTerminalBlock `json:"terminal,omitempty"`
}

type StepRenderInfo struct {
	Title          string                   `json:"title,omitempty"`
	TitlePrefix    string                   `json:"titlePrefix,omitempty"`
	Hidden         bool                     `json:"hidden,omitempty"`
	Markdown       string                   `json:"markdown,omitempty"`
	AggregationKey string                   `json:"aggregationKey,omitempty"`
	TitleParts     []StepRenderTitlePart    `json:"titleParts,omitempty"`
	ContentBlocks  []StepRenderContentBlock `json:"contentBlocks,omitempty"`
}

type StepGeneric struct {
	Args   any `json:"args,omitempty"`
	Result *struct {
		StepRenderInfo *StepRenderInfo `json:"stepRenderInfo,omitempty"`
		Output         string          `json:"output,omitempty"`
		Result         any             `json:"result,omitempty"`
	} `json:"result,omitempty"`
}

type StepErrorMessage struct {
	Error *struct {
		ShortError       string `json:"shortError,omitempty"`
		FullError        string `json:"fullError,omitempty"`
		UserErrorMessage string `json:"userErrorMessage,omitempty"`
		Message          string `json:"message,omitempty"`
		ErrorID          string `json:"errorId,omitempty"`
	} `json:"error,omitempty"`
	Effect string `json:"effect,omitempty"`
}

type StepInvokeSubagent struct {
	Subagents []struct {
		TypeName      string `json:"typeName,omitempty"`
		Role          string `json:"role,omitempty"`
		InitialPrompt string `json:"initialPrompt,omitempty"`
		Model         string `json:"model,omitempty"`
	} `json:"subagents,omitempty"`
	Results []struct {
		ConversationID string `json:"conversationId,omitempty"`
	} `json:"results,omitempty"`
}

type TrajectoryStep struct {
	Type                 string                     `json:"type"`
	Status               string                     `json:"status,omitempty"`
	Metadata             StepMetadata               `json:"metadata"`
	UserInput            *StepUserInput             `json:"userInput,omitempty"`
	PlannerResponse      *StepPlannerResponse       `json:"plannerResponse,omitempty"`
	RunCommand           *StepRunCommand            `json:"runCommand,omitempty"`
	ViewFile             *StepViewFile              `json:"viewFile,omitempty"`
	CodeAction           *StepCodeAction            `json:"codeAction,omitempty"`
	SearchWeb            *StepSearchWeb             `json:"searchWeb,omitempty"`
	AskQuestion          *StepAskQuestion           `json:"askQuestion,omitempty"`
	Generic              *StepGeneric               `json:"generic,omitempty"`
	ErrorMessage         *StepErrorMessage          `json:"errorMessage,omitempty"`
	InvokeSubagent       *StepInvokeSubagent        `json:"invokeSubagent,omitempty"`
	RequestedInteraction map[string]json.RawMessage `json:"requestedInteraction,omitempty"`
}

type GetCascadeTrajectoryStepsResponse struct {
	Steps []TrajectoryStep `json:"steps"`
}

type GetCascadeTrajectoryGeneratorMetadataRequest struct {
	CascadeID               string `json:"cascadeId"`
	GeneratorMetadataOffset int    `json:"generatorMetadataOffset"`
	IncludeMessages         bool   `json:"includeMessages"`
}

type ContextWindowMetadata struct {
	EstimatedTokensUsed FlexInt64 `json:"estimatedTokensUsed,omitempty"`
	MaxContextTokens    FlexInt64 `json:"maxContextTokens,omitempty"`
}

type GeneratorMetadataEntry struct {
	StepIndices []int `json:"stepIndices,omitempty"`
	ChatModel   *struct {
		Model             string      `json:"model,omitempty"`
		ModelDisplayName  string      `json:"modelDisplayName,omitempty"`
		Usage             *ModelUsage `json:"usage,omitempty"`
		ChatStartMetadata *struct {
			ContextWindowMetadata *ContextWindowMetadata `json:"contextWindowMetadata,omitempty"`
		} `json:"chatStartMetadata,omitempty"`
	} `json:"chatModel,omitempty"`
}

type GetCascadeTrajectoryGeneratorMetadataResponse struct {
	GeneratorMetadata []GeneratorMetadataEntry `json:"generatorMetadata"`
}

type StartCascadeRequest struct {
	Source           string        `json:"source"`
	TrajectoryType   string        `json:"trajectoryType"`
	WorkspaceURIs    []string      `json:"workspaceUris,omitempty"`
	RequestedModel   *ModelOrAlias `json:"requestedModel,omitempty"`
	ProjectEnvConfig any           `json:"projectEnvConfig,omitempty"`
}

type StartCascadeResponse struct {
	CascadeID string `json:"cascadeId"`
}

type CascadeMessageMetadata struct {
	IDEName    string `json:"ideName"`
	IDEVersion string `json:"ideVersion,omitempty"`
}

type CascadePlannerConfig struct {
	PlanModel      string        `json:"planModel,omitempty"`
	RequestedModel *ModelOrAlias `json:"requestedModel,omitempty"`
	ModelName      string        `json:"modelName,omitempty"`
}

type CascadeConfig struct {
	PlannerConfig *CascadePlannerConfig `json:"plannerConfig,omitempty"`
}

type SendUserCascadeMessageRequest struct {
	Metadata         CascadeMessageMetadata `json:"metadata"`
	CascadeID        string                 `json:"cascadeId"`
	Items            []PromptPart           `json:"items"`
	CascadeConfig    *CascadeConfig         `json:"cascadeConfig,omitempty"`
	MessageOrigin    string                 `json:"messageOrigin"`
	DeliveryStrategy string                 `json:"deliveryStrategy"`
	ClientMessageID  string                 `json:"clientMessageId"`
}

type CancelCascadeInvocationRequest struct {
	CascadeID           string `json:"cascadeId"`
	KillBackgroundTasks bool   `json:"killBackgroundTasks"`
	NotifyParent        bool   `json:"notifyParent"`
}

type RunCommandInteraction struct {
	Confirm              bool   `json:"confirm"`
	ProposedCommandLine  string `json:"proposedCommandLine,omitempty"`
	SubmittedCommandLine string `json:"submittedCommandLine,omitempty"`
}

type PermissionInteraction struct {
	Allow bool   `json:"allow"`
	Scope string `json:"scope,omitempty"`
}

type FilePermissionInteraction struct {
	Allow           bool   `json:"allow"`
	Scope           string `json:"scope,omitempty"`
	AbsolutePathURI string `json:"absolutePathUri,omitempty"`
}

type ConfirmInteraction struct {
	Confirm bool `json:"confirm"`
}

type AskQuestionResponseEntry struct {
	Question          string              `json:"question"`
	Options           []AskQuestionOption `json:"options,omitempty"`
	IsMultiSelect     bool                `json:"isMultiSelect,omitempty"`
	SelectedOptionIDs []string            `json:"selectedOptionIds,omitempty"`
	WriteInResponse   string              `json:"writeInResponse,omitempty"`
	Skipped           bool                `json:"skipped,omitempty"`
}

type AskQuestionInteraction struct {
	Responses []AskQuestionResponseEntry `json:"responses,omitempty"`
	Cancelled bool                       `json:"cancelled,omitempty"`
}

type CascadeUserInteraction struct {
	TrajectoryID        string                     `json:"trajectoryId"`
	StepIndex           int                        `json:"stepIndex"`
	RunCommand          *RunCommandInteraction     `json:"runCommand,omitempty"`
	Permission          *PermissionInteraction     `json:"permission,omitempty"`
	FilePermission      *FilePermissionInteraction `json:"filePermission,omitempty"`
	ApprovalInteraction *ConfirmInteraction        `json:"approvalInteraction,omitempty"`
	AskQuestion         *AskQuestionInteraction    `json:"askQuestion,omitempty"`
	MCP                 *ConfirmInteraction        `json:"mcp,omitempty"`
}

type HandleCascadeUserInteractionRequest struct {
	CascadeID   string                 `json:"cascadeId"`
	Interaction CascadeUserInteraction `json:"interaction"`
}

type StreamStepsPageBounds struct {
	StartIndex        int `json:"startIndex"`
	EndIndexExclusive int `json:"endIndexExclusive"`
}

type StreamAgentStateUpdatesRequest struct {
	ConversationID         string                 `json:"conversationId"`
	SubscriberID           string                 `json:"subscriberId"`
	InitialStepsPageBounds *StreamStepsPageBounds `json:"initialStepsPageBounds,omitempty"`
	TrajectoryVerbosity    string                 `json:"trajectoryVerbosity"`
}

type StreamStepsUpdate struct {
	Steps      []TrajectoryStep `json:"steps,omitempty"`
	Indices    []int            `json:"indices,omitempty"`
	StepOffset int              `json:"stepOffset,omitempty"`
}

type StreamWaitingStep struct {
	StepIndex            int                        `json:"stepIndex,omitempty"`
	TrajectoryID         string                     `json:"trajectoryId,omitempty"`
	Step                 *TrajectoryStep            `json:"step,omitempty"`
	RequestedInteraction map[string]json.RawMessage `json:"requestedInteraction,omitempty"`
}

type StreamAgentStateUpdateFrame struct {
	Update *struct {
		Status               string `json:"status,omitempty"`
		RunState             string `json:"runState,omitempty"`
		MainTrajectoryUpdate *struct {
			TrajectoryID string              `json:"trajectoryId,omitempty"`
			StepsUpdate  *StreamStepsUpdate  `json:"stepsUpdate,omitempty"`
			WaitingSteps []StreamWaitingStep `json:"waitingSteps,omitempty"`
		} `json:"mainTrajectoryUpdate,omitempty"`
		ContextWindowUsage *ContextWindowMetadata `json:"contextWindowUsage,omitempty"`
	} `json:"update,omitempty"`
}
