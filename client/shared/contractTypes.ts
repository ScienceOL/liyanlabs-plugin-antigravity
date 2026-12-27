export const capabilityKey = "antigravity";

export type AntigravityHomeKind =
  | "default"
  | "ide"
  | "insiders"
  | "custom"
  | "wsl";

export type AntigravityBillingMode =
  | "gcp_paygo"
  | "subscription"
  | "credits"
  | "unknown";

export type AntigravityRunState =
  | "idle"
  | "running"
  | "cancelling"
  | "waiting";

export type AntigravityItemKind =
  | "user_message"
  | "assistant_message"
  | "reasoning"
  | "command"
  | "file_view"
  | "code_edit"
  | "web_search"
  | "question"
  | "subagent"
  | "tool"
  | "error"
  | "system";

export type AntigravityApprovalKind =
  | "run_command"
  | "permission"
  | "file_permission"
  | "approval"
  | "ask_question"
  | "mcp"
  | "browser_setup"
  | "unknown";

export interface AntigravityProjectInfo {
  id: string;
  name: string;
  folderUri?: string;
  workspacePath?: string;
  defaultBranch?: string;
  isWorkspaceOnly?: boolean;
  hasSidecar?: boolean;
}

export interface AntigravityUserSettings {
  autoExecutionPolicy?: string;
  permissionPreset?: string;
  enableTerminalSandbox?: boolean;
  gcpRegion?: string;
}

export interface AntigravityHomeStatus {
  homeId: string;
  label: string;
  kind: AntigravityHomeKind;
  distro?: string;
  path: string;
  exists: boolean;
  daemonRunning: boolean;
  daemonKind?: string;
  lsVersion?: string;
  scheme?: string;
  port?: number;
  offlineStoreAvailable: boolean;
  threadCount: number;
}

export interface AntigravityOverview {
  connected: boolean;
  defaultHomeId: string;
  homes: AntigravityHomeStatus[];
  projects: AntigravityProjectInfo[];
  userSettings: AntigravityUserSettings;
  summary?: string;
}

export interface AntigravityAccountIdentity {
  email?: string;
  name?: string;
  tierName?: string;
  tierId?: string;
  projectId?: string;
  location?: string;
  usesGcpTos?: boolean;
  hasValidAuth: boolean;
}

export interface AntigravityCreditsInfo {
  available?: number;
  monthly?: number;
}

export interface AntigravityQuotaBucket {
  bucketId: string;
  displayName: string;
  description?: string;
  window?: string;
  remainingFraction?: number;
  usedPercent?: number;
  remainingAmount?: string;
  disabled?: boolean;
  resetTime?: string;
}

export interface AntigravityDailyBucket {
  date: string;
  tokens: number;
}

export interface AntigravityLocalStats {
  totalThreads: number;
  totalTokens: number;
  inputTokens: number;
  outputTokens: number;
  cacheReadTokens: number;
  peakDayTokens: number;
  daily: AntigravityDailyBucket[];
}

export interface AntigravityAccountStatus {
  homeId: string;
  daemonRunning: boolean;
  lsVersion?: string;
  account: AntigravityAccountIdentity;
  billingMode: AntigravityBillingMode;
  quotaAvailable: boolean;
  buckets: AntigravityQuotaBucket[];
  promptCredits?: AntigravityCreditsInfo;
  flowCredits?: AntigravityCreditsInfo;
  planName?: string;
  teamsTier?: string;
  localStats: AntigravityLocalStats;
  fetchedAt: string;
  warnings?: string[];
}

export interface AntigravityThreadSummary {
  id: string;
  homeId: string;
  title: string;
  preview?: string;
  projectId?: string;
  projectName?: string;
  workspace?: string;
  workspaces?: string[];
  runState: AntigravityRunState;
  stepCount?: number;
  archived: boolean;
  pinned: boolean;
  starred?: boolean;
  tags?: string[];
  parentConversationId?: string;
  nestingDepth?: number;
  createdAt?: string;
  updatedAt?: string;
  source?: string;
}

export interface AntigravityThreadsList {
  homeId: string;
  daemonRunning: boolean;
  items: AntigravityThreadSummary[];
  nextCursor?: string;
  total: number;
  projects: AntigravityProjectInfo[];
  workspaces: string[];
}

export interface AntigravityModelInfo {
  id: string;
  alias?: string;
  displayName: string;
  description?: string;
  tagTitle?: string;
  supportsImages?: boolean;
  supportsThinking?: boolean;
  maxTokens?: number;
  maxOutputTokens?: number;
  apiProvider?: string;
  modelProvider?: string;
  remainingFraction?: number;
  resetTime?: string;
  isDefault?: boolean;
}

export interface AntigravityModelsList {
  homeId: string;
  daemonRunning: boolean;
  defaultModel?: string;
  models: AntigravityModelInfo[];
}

export interface AntigravityContextUsage {
  estimatedTokensUsed?: number;
  maxContextTokens?: number;
  model?: string;
  modelDisplayName?: string;
  inputTokens?: number;
  outputTokens?: number;
  thinkingOutputTokens?: number;
  cacheReadTokens?: number;
}

export interface AntigravityThreadItem {
  id: string;
  stepIndex?: number;
  kind: AntigravityItemKind;
  status?: string;
  title?: string;
  text?: string;
  summary?: string;
  command?: string;
  cwd?: string;
  exitCode?: number;
  output?: string;
  filePath?: string;
  diff?: string;
  additions?: number;
  deletions?: number;
  query?: string;
  model?: string;
  createdAt?: string;
  arguments?: unknown;
  result?: unknown;
}

export interface AntigravityThreadTurn {
  id: string;
  index: number;
  status: string;
  createdAt?: string;
  model?: string;
  items: AntigravityThreadItem[];
}

export interface AntigravityApprovalQuestionOption {
  id: string;
  label: string;
  description?: string;
}

export interface AntigravityApprovalQuestion {
  id: string;
  header?: string;
  question: string;
  isMultiSelect?: boolean;
  options?: AntigravityApprovalQuestionOption[];
}

export interface AntigravityPendingApproval {
  approvalId: string;
  kind: AntigravityApprovalKind;
  supported: boolean;
  unsupportedReason?: string;
  trajectoryId?: string;
  stepIndex: number;
  title: string;
  summary?: string;
  command?: string;
  cwd?: string;
  filePath?: string;
  absolutePathUri?: string;
  diff?: string;
  questions?: AntigravityApprovalQuestion[];
  allowedDecisions: string[];
  createdAt?: string;
}

export interface AntigravityThreadRead {
  homeId: string;
  thread: AntigravityThreadSummary;
  daemonRunning: boolean;
  source: string;
  trajectoryId?: string;
  turns: AntigravityThreadTurn[];
  totalTurns: number;
  turnOffset: number;
  hasMore: boolean;
  totalSteps: number;
  activeTurnId?: string;
  pendingApprovals: AntigravityPendingApproval[];
  contextUsage?: AntigravityContextUsage;
  cursor: number;
}

export interface AntigravityPollEvent {
  cursor: number;
  type: "status" | "step" | "waiting" | "context" | "error";
  status?: string;
  stepIndex?: number;
  item?: AntigravityThreadItem;
  text?: string;
  timestamp?: string;
}

export interface AntigravityTurnPoll {
  homeId: string;
  threadId: string;
  daemonRunning: boolean;
  runState: AntigravityRunState;
  active: boolean;
  cursor: number;
  events: AntigravityPollEvent[];
  pendingApprovals: AntigravityPendingApproval[];
  contextUsage?: AntigravityContextUsage;
  truncated?: boolean;
  needsRefresh?: boolean;
  error?: string;
}

export interface AntigravityTurnStartResult {
  homeId: string;
  threadId: string;
  title?: string;
  projectId?: string;
  workspace?: string;
  model?: string;
  runState: AntigravityRunState;
  accepted: boolean;
  cursor: number;
}

export interface AntigravityThreadManageResult {
  homeId: string;
  threadId: string;
  action: string;
  title?: string;
  archived: boolean;
  pinned: boolean;
  updated: boolean;
}

export interface OverviewSnapshot {
  overview: AntigravityOverview;
  receivedAt: number;
}

export interface AccountSnapshot {
  account: AntigravityAccountStatus;
  receivedAt: number;
}
