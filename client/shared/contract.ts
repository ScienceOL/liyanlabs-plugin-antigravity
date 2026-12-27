import type {
  AntigravityAccountIdentity,
  AntigravityAccountStatus,
  AntigravityApprovalKind,
  AntigravityApprovalQuestion,
  AntigravityBillingMode,
  AntigravityContextUsage,
  AntigravityCreditsInfo,
  AntigravityHomeKind,
  AntigravityHomeStatus,
  AntigravityItemKind,
  AntigravityLocalStats,
  AntigravityModelInfo,
  AntigravityModelsList,
  AntigravityOverview,
  AntigravityPendingApproval,
  AntigravityPollEvent,
  AntigravityProjectInfo,
  AntigravityQuotaBucket,
  AntigravityRunState,
  AntigravityThreadItem,
  AntigravityThreadManageResult,
  AntigravityThreadRead,
  AntigravityThreadSummary,
  AntigravityThreadTurn,
  AntigravityThreadsList,
  AntigravityTurnPoll,
  AntigravityTurnStartResult,
  AntigravityUserSettings,
} from "./contractTypes";
import type { ClientModuleToolResult } from "./hostTypes";

export * from "./contractTypes";

type UnknownRecord = Record<string, unknown>;

function asRecord(value: unknown): UnknownRecord | null {
  if (!value || typeof value !== "object" || Array.isArray(value)) return null;
  return value as UnknownRecord;
}

function asString(value: unknown): string {
  return typeof value === "string" ? value : "";
}

function asOptString(value: unknown): string | undefined {
  return typeof value === "string" && value.length > 0 ? value : undefined;
}

function asNumber(value: unknown, fallback = 0): number {
  return typeof value === "number" && Number.isFinite(value) ? value : fallback;
}

function asOptNumber(value: unknown): number | undefined {
  return typeof value === "number" && Number.isFinite(value) ? value : undefined;
}

function asBool(value: unknown, fallback = false): boolean {
  return typeof value === "boolean" ? value : fallback;
}

function asStringArray(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((entry): entry is string => typeof entry === "string");
}

function extractToolJSON(result: ClientModuleToolResult, label: string): UnknownRecord {
  if (result.isError) {
    const errText = result.content
      .map((block) => (block.type === "text" ? block.text : ""))
      .filter(Boolean)
      .join("\n");
    throw new Error(errText || `Antigravity ${label} failed`);
  }
  if (result.structuredContent && asRecord(result.structuredContent)) {
    return result.structuredContent;
  }
  for (const block of result.content) {
    if (block.type === "json" && asRecord(block.json)) {
      return block.json;
    }
    if (block.type === "text" && block.text.trim().startsWith("{")) {
      try {
        const parsed = JSON.parse(block.text) as unknown;
        const rec = asRecord(parsed);
        if (rec) return rec;
      } catch {
        // ignore non-JSON text blocks
      }
    }
  }
  throw new Error(`Invalid Antigravity ${label} payload`);
}

function normalizeHomeKind(raw: unknown): AntigravityHomeKind {
  switch (raw) {
    case "default":
    case "ide":
    case "insiders":
    case "custom":
    case "wsl":
      return raw;
    default:
      return "default";
  }
}

function normalizeBillingMode(raw: unknown): AntigravityBillingMode {
  switch (raw) {
    case "gcp_paygo":
    case "subscription":
    case "credits":
    case "unknown":
      return raw;
    default:
      return "unknown";
  }
}

function normalizeRunState(raw: unknown): AntigravityRunState {
  switch (raw) {
    case "running":
    case "cancelling":
    case "waiting":
    case "idle":
      return raw;
    default:
      return "idle";
  }
}

function normalizeItemKind(raw: unknown): AntigravityItemKind {
  switch (raw) {
    case "user_message":
    case "assistant_message":
    case "reasoning":
    case "command":
    case "file_view":
    case "code_edit":
    case "web_search":
    case "question":
    case "subagent":
    case "tool":
    case "error":
    case "system":
      return raw;
    default:
      return "tool";
  }
}

function normalizeApprovalKind(raw: unknown): AntigravityApprovalKind {
  switch (raw) {
    case "run_command":
    case "permission":
    case "file_permission":
    case "approval":
    case "ask_question":
    case "mcp":
    case "browser_setup":
      return raw;
    default:
      return "unknown";
  }
}

function decodeProject(raw: unknown): AntigravityProjectInfo | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const id = asString(rec.id);
  if (!id) return null;
  return {
    id,
    name: asString(rec.name) || id,
    folderUri: asOptString(rec.folderUri),
    workspacePath: asOptString(rec.workspacePath),
    defaultBranch: asOptString(rec.defaultBranch),
    isWorkspaceOnly: typeof rec.isWorkspaceOnly === "boolean" ? rec.isWorkspaceOnly : undefined,
    hasSidecar: typeof rec.hasSidecar === "boolean" ? rec.hasSidecar : undefined,
  };
}

function decodeHomeStatus(raw: unknown): AntigravityHomeStatus | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const homeId = asString(rec.homeId);
  if (!homeId) return null;
  return {
    homeId,
    label: asString(rec.label) || homeId,
    kind: normalizeHomeKind(rec.kind),
    distro: asOptString(rec.distro),
    path: asString(rec.path),
    exists: asBool(rec.exists),
    daemonRunning: asBool(rec.daemonRunning),
    daemonKind: asOptString(rec.daemonKind),
    lsVersion: asOptString(rec.lsVersion),
    scheme: asOptString(rec.scheme),
    port: asOptNumber(rec.port),
    offlineStoreAvailable: asBool(rec.offlineStoreAvailable),
    threadCount: asNumber(rec.threadCount),
  };
}

export function decodeOverview(result: ClientModuleToolResult): AntigravityOverview {
  const rec = extractToolJSON(result, "overview");
  const homes = Array.isArray(rec.homes)
    ? rec.homes
        .map(decodeHomeStatus)
        .filter((item): item is AntigravityHomeStatus => item !== null)
    : [];
  const projects = Array.isArray(rec.projects)
    ? rec.projects
        .map(decodeProject)
        .filter((item): item is AntigravityProjectInfo => item !== null)
    : [];
  const settingsRec = asRecord(rec.userSettings);
  const userSettings: AntigravityUserSettings = settingsRec
    ? {
        autoExecutionPolicy: asOptString(settingsRec.autoExecutionPolicy),
        permissionPreset: asOptString(settingsRec.permissionPreset),
        enableTerminalSandbox:
          typeof settingsRec.enableTerminalSandbox === "boolean"
            ? settingsRec.enableTerminalSandbox
            : undefined,
        gcpRegion: asOptString(settingsRec.gcpRegion),
      }
    : {};
  return {
    connected: asBool(rec.connected),
    defaultHomeId: asString(rec.defaultHomeId) || homes[0]?.homeId || "",
    homes,
    projects,
    userSettings,
    summary: asOptString(rec.summary),
  };
}

function decodeCredits(raw: unknown): AntigravityCreditsInfo | undefined {
  const rec = asRecord(raw);
  if (!rec) return undefined;
  const available = asOptNumber(rec.available);
  const monthly = asOptNumber(rec.monthly);
  if (available === undefined && monthly === undefined) return undefined;
  return { available, monthly };
}

function decodeQuotaBucket(raw: unknown): AntigravityQuotaBucket | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const bucketId = asString(rec.bucketId);
  if (!bucketId) return null;
  return {
    bucketId,
    displayName: asString(rec.displayName) || bucketId,
    description: asOptString(rec.description),
    window: asOptString(rec.window),
    remainingFraction: asOptNumber(rec.remainingFraction),
    usedPercent: asOptNumber(rec.usedPercent),
    remainingAmount: asOptString(rec.remainingAmount),
    disabled: typeof rec.disabled === "boolean" ? rec.disabled : undefined,
    resetTime: asOptString(rec.resetTime),
  };
}

function decodeLocalStats(raw: unknown): AntigravityLocalStats {
  const rec = asRecord(raw);
  const daily = Array.isArray(rec?.daily)
    ? rec.daily
        .map((entry) => {
          const item = asRecord(entry);
          if (!item || !asString(item.date)) return null;
          return { date: asString(item.date), tokens: asNumber(item.tokens) };
        })
        .filter((entry): entry is { date: string; tokens: number } => entry !== null)
    : [];
  return {
    totalThreads: asNumber(rec?.totalThreads),
    totalTokens: asNumber(rec?.totalTokens),
    inputTokens: asNumber(rec?.inputTokens),
    outputTokens: asNumber(rec?.outputTokens),
    cacheReadTokens: asNumber(rec?.cacheReadTokens),
    peakDayTokens: asNumber(rec?.peakDayTokens),
    daily,
  };
}

export function decodeAccountStatus(
  result: ClientModuleToolResult,
): AntigravityAccountStatus {
  const rec = extractToolJSON(result, "account.status");
  const accRec = asRecord(rec.account);
  const account: AntigravityAccountIdentity = {
    email: asOptString(accRec?.email),
    name: asOptString(accRec?.name),
    tierName: asOptString(accRec?.tierName),
    tierId: asOptString(accRec?.tierId),
    projectId: asOptString(accRec?.projectId),
    location: asOptString(accRec?.location),
    usesGcpTos: typeof accRec?.usesGcpTos === "boolean" ? accRec.usesGcpTos : undefined,
    hasValidAuth: asBool(accRec?.hasValidAuth),
  };
  const buckets = Array.isArray(rec.buckets)
    ? rec.buckets
        .map(decodeQuotaBucket)
        .filter((entry): entry is AntigravityQuotaBucket => entry !== null)
    : [];
  const warnings = asStringArray(rec.warnings);
  return {
    homeId: asString(rec.homeId),
    daemonRunning: asBool(rec.daemonRunning),
    lsVersion: asOptString(rec.lsVersion),
    account,
    billingMode: normalizeBillingMode(rec.billingMode),
    quotaAvailable: asBool(rec.quotaAvailable),
    buckets,
    promptCredits: decodeCredits(rec.promptCredits),
    flowCredits: decodeCredits(rec.flowCredits),
    planName: asOptString(rec.planName),
    teamsTier: asOptString(rec.teamsTier),
    localStats: decodeLocalStats(rec.localStats),
    fetchedAt: asString(rec.fetchedAt),
    warnings: warnings.length > 0 ? warnings : undefined,
  };
}

function decodeThreadSummary(raw: unknown): AntigravityThreadSummary | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const id = asString(rec.id);
  if (!id) return null;
  const workspaces = asStringArray(rec.workspaces);
  const tags = asStringArray(rec.tags);
  return {
    id,
    homeId: asString(rec.homeId),
    title: asString(rec.title) || id,
    preview: asOptString(rec.preview),
    projectId: asOptString(rec.projectId),
    projectName: asOptString(rec.projectName),
    workspace: asOptString(rec.workspace),
    workspaces: workspaces.length > 0 ? workspaces : undefined,
    runState: normalizeRunState(rec.runState),
    stepCount: asOptNumber(rec.stepCount),
    archived: asBool(rec.archived),
    pinned: asBool(rec.pinned),
    starred: typeof rec.starred === "boolean" ? rec.starred : undefined,
    tags: tags.length > 0 ? tags : undefined,
    parentConversationId: asOptString(rec.parentConversationId),
    nestingDepth: asOptNumber(rec.nestingDepth),
    createdAt: asOptString(rec.createdAt),
    updatedAt: asOptString(rec.updatedAt),
    source: asOptString(rec.source),
  };
}

export function decodeThreadsList(
  result: ClientModuleToolResult,
): AntigravityThreadsList {
  const rec = extractToolJSON(result, "threads.list");
  const items = Array.isArray(rec.items)
    ? rec.items
        .map(decodeThreadSummary)
        .filter((entry): entry is AntigravityThreadSummary => entry !== null)
    : [];
  const projects = Array.isArray(rec.projects)
    ? rec.projects
        .map(decodeProject)
        .filter((entry): entry is AntigravityProjectInfo => entry !== null)
    : [];
  return {
    homeId: asString(rec.homeId),
    daemonRunning: asBool(rec.daemonRunning),
    items,
    nextCursor: asOptString(rec.nextCursor),
    total: asNumber(rec.total, items.length),
    projects,
    workspaces: asStringArray(rec.workspaces),
  };
}

function decodeModelInfo(raw: unknown): AntigravityModelInfo | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const id = asString(rec.id);
  if (!id) return null;
  return {
    id,
    alias: asOptString(rec.alias),
    displayName: asString(rec.displayName) || id,
    description: asOptString(rec.description),
    tagTitle: asOptString(rec.tagTitle),
    supportsImages: typeof rec.supportsImages === "boolean" ? rec.supportsImages : undefined,
    supportsThinking:
      typeof rec.supportsThinking === "boolean" ? rec.supportsThinking : undefined,
    maxTokens: asOptNumber(rec.maxTokens),
    maxOutputTokens: asOptNumber(rec.maxOutputTokens),
    apiProvider: asOptString(rec.apiProvider),
    modelProvider: asOptString(rec.modelProvider),
    remainingFraction: asOptNumber(rec.remainingFraction),
    resetTime: asOptString(rec.resetTime),
    isDefault: typeof rec.isDefault === "boolean" ? rec.isDefault : undefined,
  };
}

export function decodeModelsList(
  result: ClientModuleToolResult,
): AntigravityModelsList {
  const rec = extractToolJSON(result, "models.list");
  const models = Array.isArray(rec.models)
    ? rec.models
        .map(decodeModelInfo)
        .filter((entry): entry is AntigravityModelInfo => entry !== null)
    : [];
  return {
    homeId: asString(rec.homeId),
    daemonRunning: asBool(rec.daemonRunning),
    defaultModel: asOptString(rec.defaultModel),
    models,
  };
}

function decodeContextUsage(raw: unknown): AntigravityContextUsage | undefined {
  const rec = asRecord(raw);
  if (!rec) return undefined;
  return {
    estimatedTokensUsed: asOptNumber(rec.estimatedTokensUsed),
    maxContextTokens: asOptNumber(rec.maxContextTokens),
    model: asOptString(rec.model),
    modelDisplayName: asOptString(rec.modelDisplayName),
    inputTokens: asOptNumber(rec.inputTokens),
    outputTokens: asOptNumber(rec.outputTokens),
    thinkingOutputTokens: asOptNumber(rec.thinkingOutputTokens),
    cacheReadTokens: asOptNumber(rec.cacheReadTokens),
  };
}

function decodeThreadItem(raw: unknown): AntigravityThreadItem | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const id = asString(rec.id);
  if (!id) return null;
  return {
    id,
    stepIndex: asOptNumber(rec.stepIndex),
    kind: normalizeItemKind(rec.kind),
    status: asOptString(rec.status),
    title: asOptString(rec.title),
    text: asOptString(rec.text),
    summary: asOptString(rec.summary),
    command: asOptString(rec.command),
    cwd: asOptString(rec.cwd),
    exitCode: asOptNumber(rec.exitCode),
    output: asOptString(rec.output),
    filePath: asOptString(rec.filePath),
    diff: asOptString(rec.diff),
    additions: asOptNumber(rec.additions),
    deletions: asOptNumber(rec.deletions),
    query: asOptString(rec.query),
    model: asOptString(rec.model),
    createdAt: asOptString(rec.createdAt),
    arguments: rec.arguments,
    result: rec.result,
  };
}

function decodeThreadTurn(raw: unknown): AntigravityThreadTurn | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const id = asString(rec.id);
  if (!id) return null;
  const items = Array.isArray(rec.items)
    ? rec.items
        .map(decodeThreadItem)
        .filter((entry): entry is AntigravityThreadItem => entry !== null)
    : [];
  return {
    id,
    index: asNumber(rec.index),
    status: asString(rec.status) || "completed",
    createdAt: asOptString(rec.createdAt),
    model: asOptString(rec.model),
    items,
  };
}

function decodeApprovalQuestion(raw: unknown): AntigravityApprovalQuestion | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const id = asString(rec.id);
  const question = asString(rec.question);
  if (!id && !question) return null;
  const options = Array.isArray(rec.options)
    ? rec.options
        .map((opt) => {
          const optRec = asRecord(opt);
          if (!optRec) return null;
          const optId = asString(optRec.id);
          const label = asString(optRec.label) || optId;
          if (!label) return null;
          return {
            id: optId || label,
            label,
            description: asOptString(optRec.description),
          };
        })
        .filter((entry): entry is NonNullable<typeof entry> => entry !== null)
    : undefined;
  return {
    id: id || question,
    header: asOptString(rec.header),
    question: question || id,
    isMultiSelect: typeof rec.isMultiSelect === "boolean" ? rec.isMultiSelect : undefined,
    options: options && options.length > 0 ? options : undefined,
  };
}

function decodePendingApproval(raw: unknown): AntigravityPendingApproval | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const approvalId = asString(rec.approvalId);
  if (!approvalId) return null;
  const questions = Array.isArray(rec.questions)
    ? rec.questions
        .map(decodeApprovalQuestion)
        .filter((entry): entry is AntigravityApprovalQuestion => entry !== null)
    : undefined;
  return {
    approvalId,
    kind: normalizeApprovalKind(rec.kind),
    supported: asBool(rec.supported, true),
    unsupportedReason: asOptString(rec.unsupportedReason),
    trajectoryId: asOptString(rec.trajectoryId),
    stepIndex: asNumber(rec.stepIndex),
    title: asString(rec.title) || "Approval required",
    summary: asOptString(rec.summary),
    command: asOptString(rec.command),
    cwd: asOptString(rec.cwd),
    filePath: asOptString(rec.filePath),
    absolutePathUri: asOptString(rec.absolutePathUri),
    diff: asOptString(rec.diff),
    questions: questions && questions.length > 0 ? questions : undefined,
    allowedDecisions: asStringArray(rec.allowedDecisions),
    createdAt: asOptString(rec.createdAt),
  };
}

export function decodeThreadRead(
  result: ClientModuleToolResult,
): AntigravityThreadRead {
  const rec = extractToolJSON(result, "thread.read");
  const thread = decodeThreadSummary(rec.thread);
  if (!thread) {
    throw new Error("Invalid Antigravity thread.read payload: missing thread");
  }
  const turns = Array.isArray(rec.turns)
    ? rec.turns
        .map(decodeThreadTurn)
        .filter((entry): entry is AntigravityThreadTurn => entry !== null)
    : [];
  const pendingApprovals = Array.isArray(rec.pendingApprovals)
    ? rec.pendingApprovals
        .map(decodePendingApproval)
        .filter((entry): entry is AntigravityPendingApproval => entry !== null)
    : [];
  return {
    homeId: asString(rec.homeId),
    thread,
    daemonRunning: asBool(rec.daemonRunning),
    source: asString(rec.source) || "daemon",
    trajectoryId: asOptString(rec.trajectoryId),
    turns,
    totalTurns: asNumber(rec.totalTurns, turns.length),
    turnOffset: asNumber(rec.turnOffset),
    hasMore: asBool(rec.hasMore),
    totalSteps: asNumber(rec.totalSteps),
    activeTurnId: asOptString(rec.activeTurnId),
    pendingApprovals,
    contextUsage: decodeContextUsage(rec.contextUsage),
    cursor: asNumber(rec.cursor),
  };
}

function decodePollEvent(raw: unknown): AntigravityPollEvent | null {
  const rec = asRecord(raw);
  if (!rec) return null;
  const type = rec.type;
  if (
    type !== "status" &&
    type !== "step" &&
    type !== "waiting" &&
    type !== "context" &&
    type !== "error"
  ) {
    return null;
  }
  return {
    cursor: asNumber(rec.cursor),
    type,
    status: asOptString(rec.status),
    stepIndex: asOptNumber(rec.stepIndex),
    item: decodeThreadItem(rec.item) ?? undefined,
    text: asOptString(rec.text),
    timestamp: asOptString(rec.timestamp),
  };
}

export function decodeTurnPoll(
  result: ClientModuleToolResult,
): AntigravityTurnPoll {
  const rec = extractToolJSON(result, "turn.poll");
  const events = Array.isArray(rec.events)
    ? rec.events
        .map(decodePollEvent)
        .filter((entry): entry is AntigravityPollEvent => entry !== null)
    : [];
  const pendingApprovals = Array.isArray(rec.pendingApprovals)
    ? rec.pendingApprovals
        .map(decodePendingApproval)
        .filter((entry): entry is AntigravityPendingApproval => entry !== null)
    : [];
  return {
    homeId: asString(rec.homeId),
    threadId: asString(rec.threadId),
    daemonRunning: asBool(rec.daemonRunning),
    runState: normalizeRunState(rec.runState),
    active: asBool(rec.active),
    cursor: asNumber(rec.cursor),
    events,
    pendingApprovals,
    contextUsage: decodeContextUsage(rec.contextUsage),
    truncated: typeof rec.truncated === "boolean" ? rec.truncated : undefined,
    needsRefresh: typeof rec.needsRefresh === "boolean" ? rec.needsRefresh : undefined,
    error: asOptString(rec.error),
  };
}

export function decodeTurnStart(
  result: ClientModuleToolResult,
): AntigravityTurnStartResult {
  const rec = extractToolJSON(result, "turn.start");
  const threadId = asString(rec.threadId);
  if (!threadId) {
    throw new Error("Invalid Antigravity turn start payload: missing threadId");
  }
  return {
    homeId: asString(rec.homeId),
    threadId,
    title: asOptString(rec.title),
    projectId: asOptString(rec.projectId),
    workspace: asOptString(rec.workspace),
    model: asOptString(rec.model),
    runState: normalizeRunState(rec.runState),
    accepted: asBool(rec.accepted, true),
    cursor: asNumber(rec.cursor),
  };
}

export function decodeThreadManage(
  result: ClientModuleToolResult,
): AntigravityThreadManageResult {
  const rec = extractToolJSON(result, "thread.manage");
  return {
    homeId: asString(rec.homeId),
    threadId: asString(rec.threadId),
    action: asString(rec.action),
    title: asOptString(rec.title),
    archived: asBool(rec.archived),
    pinned: asBool(rec.pinned),
    updated: asBool(rec.updated, true),
  };
}
