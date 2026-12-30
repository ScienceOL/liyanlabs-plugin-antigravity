import type {
  AntigravityAccountStatus,
  AntigravityBillingMode,
  AntigravityHomeKind,
  AntigravityRunState,
} from "./contractTypes";

export interface AntigravityLabels {
  title: string;
  refresh: string;
  refreshing: string;
  refreshed: string;
  retry: string;
  home: string;
  chooseHome: string;
  homeDefault: string;
  homeIDE: string;
  homeInsiders: string;
  homeCustom: string;
  homeWSL: string;
  allThreads: string;
  switchThread: string;
  tabsThreads: string;
  tabsChat: string;
  usage: string;
  recentThreads: string;
  archivedThreads: string;
  allWorkspaces: string;
  defaultWorkspace: string;
  workspaceDir: string;
  workspacePlaceholder: string;
  projectsLabel: string;
  searchPlaceholder: string;
  loadingThreads: string;
  loadingThread: string;
  loadingUsage: string;
  noThreads: string;
  loadMore: string;
  loadEarlier: string;
  earlierTurnsSuffix: string;
  emptyThreadHistory: string;
  stepsGroupLabel: string;
  commandsCountLabel: string;
  filesCountLabel: string;
  toolsCountLabel: string;
  reasoningCountLabel: string;
  webSearchesCountLabel: string;
  subagentsCountLabel: string;
  untitledThread: string;
  moreActions: string;
  rename: string;
  renamePlaceholder: string;
  pin: string;
  unpin: string;
  archive: string;
  unarchive: string;
  deleteAction: string;
  save: string;
  cancel: string;
  send: string;
  stop: string;
  hubPromptPlaceholder: string;
  threadPromptPlaceholder: string;
  offlineComposerPlaceholder: string;
  composerOptions: string;
  modelLabel: string;
  defaultOption: string;
  daemonOnline: string;
  daemonOffline: string;
  offlineBanner: string;
  overviewFailed: string;
  statusIdle: string;
  statusRunning: string;
  statusWaiting: string;
  statusCancelling: string;
  billingPaygo: string;
  billingSubscription: string;
  billingCredits: string;
  billingUnknown: string;
  paygoNoBucketNote: string;
  usageTrends: string;
  hideTrends: string;
  recent14Days: string;
  localThreads: string;
  tokensLabel: string;
  peakDaily: string;
  dailyUsageTitle: string;
  promptCredits: string;
  flowCredits: string;
  usedSuffix: string;
  remainingSuffix: string;
  resetsAt: string;
  updatedAt: string;
  contextLabel: string;
  reasoningTitle: string;
  commandTitle: string;
  fileViewTitle: string;
  codeEditTitle: string;
  webSearchTitle: string;
  questionTitle: string;
  subagentTitle: string;
  toolTitle: string;
  systemTitle: string;
  errorTitle: string;
  approvalRequired: string;
  approvalCommand: string;
  approvalPermission: string;
  approvalFilePermission: string;
  approvalMcp: string;
  approvalQuestion: string;
  approvalGeneric: string;
  approvalBrowserSetup: string;
  openInAntigravityHint: string;
  allowOnce: string;
  allowConversation: string;
  allowWorkspace: string;
  decline: string;
  submitAnswers: string;
  answerPlaceholder: string;
  commandOverridePlaceholder: string;
  offlineHistoryNotice: string;
  justNow: string;
  minutesAgo: (count: number) => string;
  hoursAgo: (count: number) => string;
  daysAgo: (count: number) => string;
  settingsTitle: string;
  settingsSubtitle: string;
  settingsDaemonSection: string;
  settingsDaemonReady: string;
  settingsDaemonOffline: string;
  settingsChecking: string;
  settingsOfflineHint: string;
  settingsHomesSection: string;
  settingsHomesEmpty: string;
  settingsDefaultBadge: string;
  settingsProjectsSection: string;
  settingsProjectsEmpty: string;
  settingsUserConfigSection: string;
  settingsOfflineStoreReady: string;
}

const en: AntigravityLabels = {
  title: "Antigravity",
  refresh: "Refresh",
  refreshing: "Refreshing…",
  refreshed: "Refreshed",
  retry: "Retry",
  home: "Home",
  chooseHome: "Choose home",
  homeDefault: "Default",
  homeIDE: "IDE",
  homeInsiders: "Insiders",
  homeCustom: "Custom",
  homeWSL: "WSL",
  allThreads: "All threads",
  switchThread: "Switch thread",
  tabsThreads: "Threads",
  tabsChat: "Conversation",
  usage: "Account & quota",
  recentThreads: "Recent",
  archivedThreads: "Archived",
  allWorkspaces: "All workspaces",
  defaultWorkspace: "Workspace",
  workspaceDir: "Workspace or project",
  workspacePlaceholder: "Path to workspace folder…",
  projectsLabel: "Projects",
  searchPlaceholder: "Search threads…",
  loadingThreads: "Loading threads…",
  loadingThread: "Loading conversation…",
  loadingUsage: "Checking Antigravity status…",
  noThreads: "No conversations yet.",
  loadMore: "Load more",
  loadEarlier: "Load earlier turns",
  earlierTurnsSuffix: "earlier",
  emptyThreadHistory: "No messages in this conversation yet.",
  stepsGroupLabel: "steps",
  commandsCountLabel: "commands",
  filesCountLabel: "files",
  toolsCountLabel: "tools",
  reasoningCountLabel: "thoughts",
  webSearchesCountLabel: "searches",
  subagentsCountLabel: "subagents",
  untitledThread: "Untitled thread",
  moreActions: "More actions",
  rename: "Rename",
  renamePlaceholder: "Thread title",
  pin: "Pin",
  unpin: "Unpin",
  archive: "Archive",
  unarchive: "Unarchive",
  deleteAction: "Delete",
  save: "Save",
  cancel: "Cancel",
  send: "Send",
  stop: "Stop",
  hubPromptPlaceholder: "Start a new Antigravity conversation…",
  threadPromptPlaceholder: "Send a follow-up message…",
  offlineComposerPlaceholder: "Open Antigravity App on this device to send messages…",
  composerOptions: "Model & options",
  modelLabel: "Model",
  defaultOption: "Default",
  daemonOnline: "Daemon online",
  daemonOffline: "Daemon offline",
  offlineBanner:
    "Antigravity daemon is offline on this device. Viewing local SQLite & transcript history; open Antigravity App to run turns.",
  overviewFailed: "Failed to inspect local Antigravity environment.",
  statusIdle: "Idle",
  statusRunning: "Running",
  statusWaiting: "Waiting",
  statusCancelling: "Cancelling",
  billingPaygo: "GCP Pay-as-you-go",
  billingSubscription: "Subscription",
  billingCredits: "Credits",
  billingUnknown: "Local",
  paygoNoBucketNote: "Metered via GCP Pay-as-you-go (no fixed window quota)",
  usageTrends: "14-day stats",
  hideTrends: "Hide stats",
  recent14Days: "Last 14 days (local)",
  localThreads: "threads",
  tokensLabel: "tokens",
  peakDaily: "Peak",
  dailyUsageTitle: "14-day local token usage",
  promptCredits: "Prompt credits",
  flowCredits: "Flow credits",
  usedSuffix: "used",
  remainingSuffix: "left",
  resetsAt: "Resets",
  updatedAt: "Updated",
  contextLabel: "Context",
  reasoningTitle: "Thinking",
  commandTitle: "Command",
  fileViewTitle: "Read file",
  codeEditTitle: "Edit",
  webSearchTitle: "Web search",
  questionTitle: "Question",
  subagentTitle: "Subagent",
  toolTitle: "Tool",
  systemTitle: "System",
  errorTitle: "Error",
  approvalRequired: "Action required",
  approvalCommand: "Run command",
  approvalPermission: "Permission",
  approvalFilePermission: "File permission",
  approvalMcp: "MCP tool",
  approvalQuestion: "Question",
  approvalGeneric: "Approval",
  approvalBrowserSetup: "Browser setup",
  openInAntigravityHint:
    "This step requires native browser setup inside the Antigravity App on this device.",
  allowOnce: "Allow",
  allowConversation: "Allow for thread",
  allowWorkspace: "Allow for workspace",
  decline: "Decline",
  submitAnswers: "Submit",
  answerPlaceholder: "Type your response…",
  commandOverridePlaceholder: "Optional edited command…",
  offlineHistoryNotice: "Showing offline local transcript (daemon not running).",
  justNow: "Just now",
  minutesAgo: (count) => `${count}m ago`,
  hoursAgo: (count) => `${count}h ago`,
  daysAgo: (count) => `${count}d ago`,
  settingsTitle: "Antigravity",
  settingsSubtitle:
    "Local-first connection to the Antigravity Hub/LS daemon and SQLite transcript store on this device.",
  settingsDaemonSection: "Local Daemon",
  settingsDaemonReady: "Connected",
  settingsDaemonOffline: "Offline",
  settingsChecking: "Checking local daemon…",
  settingsOfflineHint:
    "Start the Antigravity desktop app or IDE on this device so its loopback daemon descriptor appears under ~/.gemini/antigravity/daemon.",
  settingsHomesSection: "Discovered Homes",
  settingsHomesEmpty: "No Antigravity home directories found.",
  settingsDefaultBadge: "Default",
  settingsProjectsSection: "Configured Projects",
  settingsProjectsEmpty: "No saved projects found under ~/.gemini/config/projects.",
  settingsUserConfigSection: "Antigravity Settings",
  settingsOfflineStoreReady: "SQLite history ready",
};

const zh: AntigravityLabels = {
  title: "Antigravity",
  refresh: "刷新",
  refreshing: "正在刷新…",
  refreshed: "已刷新",
  retry: "重试",
  home: "实例",
  chooseHome: "选择实例",
  homeDefault: "默认",
  homeIDE: "IDE",
  homeInsiders: "Insiders",
  homeCustom: "自定义",
  homeWSL: "WSL",
  allThreads: "全部对话",
  switchThread: "切换对话",
  tabsThreads: "对话",
  tabsChat: "会话",
  usage: "账号与配额",
  recentThreads: "最近",
  archivedThreads: "已归档",
  allWorkspaces: "全部工作区",
  defaultWorkspace: "工作区",
  workspaceDir: "工作区或项目",
  workspacePlaceholder: "输入工作区绝对路径…",
  projectsLabel: "项目",
  searchPlaceholder: "搜索对话…",
  loadingThreads: "正在加载对话…",
  loadingThread: "正在加载会话内容…",
  loadingUsage: "正在检查 Antigravity 状态…",
  noThreads: "暂无对话。",
  loadMore: "加载更多",
  loadEarlier: "加载更早轮次",
  earlierTurnsSuffix: "轮更早记录",
  emptyThreadHistory: "此对话暂无消息记录。",
  stepsGroupLabel: "步操作",
  commandsCountLabel: "条命令",
  filesCountLabel: "个文件",
  toolsCountLabel: "次工具",
  reasoningCountLabel: "段思考",
  webSearchesCountLabel: "次检索",
  subagentsCountLabel: "个子任务",
  untitledThread: "未命名对话",
  moreActions: "更多操作",
  rename: "重命名",
  renamePlaceholder: "对话标题",
  pin: "置顶",
  unpin: "取消置顶",
  archive: "归档",
  unarchive: "取消归档",
  deleteAction: "删除",
  save: "保存",
  cancel: "取消",
  send: "发送",
  stop: "停止",
  hubPromptPlaceholder: "发起新的 Antigravity 对话…",
  threadPromptPlaceholder: "继续发送指令…",
  offlineComposerPlaceholder: "请在本机打开 Antigravity 应用以发送消息…",
  composerOptions: "模型与选项",
  modelLabel: "模型",
  defaultOption: "默认",
  daemonOnline: "守护进程在线",
  daemonOffline: "守护进程离线",
  offlineBanner:
    "当前设备上的 Antigravity 守护进程未运行，正在查看本地 SQLite 与记录历史；打开 Antigravity 应用即可实时运行对话。",
  overviewFailed: "无法检测本地 Antigravity 环境。",
  statusIdle: "空闲",
  statusRunning: "运行中",
  statusWaiting: "等待确认",
  statusCancelling: "正在取消",
  billingPaygo: "GCP 按量计费",
  billingSubscription: "订阅配额",
  billingCredits: "额度",
  billingUnknown: "本地",
  paygoNoBucketNote: "GCP 按量计费（无固定窗口配额限制）",
  usageTrends: "14 天统计",
  hideTrends: "收起统计",
  recent14Days: "近 14 天（本地记录）",
  localThreads: "个对话",
  tokensLabel: "tokens",
  peakDaily: "峰值",
  dailyUsageTitle: "近 14 天本地 token 用量",
  promptCredits: "Prompt 额度",
  flowCredits: "Flow 额度",
  usedSuffix: "已用",
  remainingSuffix: "剩余",
  resetsAt: "重置",
  updatedAt: "更新于",
  contextLabel: "上下文",
  reasoningTitle: "思考",
  commandTitle: "命令",
  fileViewTitle: "查看文件",
  codeEditTitle: "修改代码",
  webSearchTitle: "网络搜索",
  questionTitle: "提问",
  subagentTitle: "子代理",
  toolTitle: "工具",
  systemTitle: "系统",
  errorTitle: "错误",
  approvalRequired: "需要处理",
  approvalCommand: "执行命令",
  approvalPermission: "权限申请",
  approvalFilePermission: "文件权限",
  approvalMcp: "MCP 工具",
  approvalQuestion: "待回答问题",
  approvalGeneric: "确认操作",
  approvalBrowserSetup: "浏览器初始化",
  openInAntigravityHint:
    "此步骤需要在本机 Antigravity 应用中完成浏览器授权，暂不支持远程响应。",
  allowOnce: "允许本次",
  allowConversation: "本对话允许",
  allowWorkspace: "本工作区允许",
  decline: "拒绝",
  submitAnswers: "提交回答",
  answerPlaceholder: "输入回答…",
  commandOverridePlaceholder: "可选：修改将执行的命令…",
  offlineHistoryNotice: "当前展示本地离线记录（守护进程未运行）。",
  justNow: "刚刚",
  minutesAgo: (count) => `${count} 分钟前`,
  hoursAgo: (count) => `${count} 小时前`,
  daysAgo: (count) => `${count} 天前`,
  settingsTitle: "Antigravity",
  settingsSubtitle:
    "本地优先连接当前设备上的 Antigravity Hub/LS 守护进程与本地 SQLite 历史库。",
  settingsDaemonSection: "本地守护进程",
  settingsDaemonReady: "已连接",
  settingsDaemonOffline: "未运行",
  settingsChecking: "正在检测本地守护进程…",
  settingsOfflineHint:
    "请在当前设备上启动 Antigravity 桌面应用或 IDE，使其在 ~/.gemini/antigravity/daemon 中发布本地环回描述符。",
  settingsHomesSection: "发现的数据目录",
  settingsHomesEmpty: "未发现 Antigravity 数据目录。",
  settingsDefaultBadge: "默认",
  settingsProjectsSection: "已配置项目",
  settingsProjectsEmpty: "在 ~/.gemini/config/projects 下未找到项目配置。",
  settingsUserConfigSection: "Antigravity 用户设置",
  settingsOfflineStoreReady: "本地历史可用",
};

const ja: AntigravityLabels = {
  title: "Antigravity",
  refresh: "更新",
  refreshing: "更新中…",
  refreshed: "更新済み",
  retry: "再試行",
  home: "ホーム",
  chooseHome: "ホームを選択",
  homeDefault: "デフォルト",
  homeIDE: "IDE",
  homeInsiders: "Insiders",
  homeCustom: "カスタム",
  homeWSL: "WSL",
  allThreads: "すべてのスレッド",
  switchThread: "スレッドを切り替え",
  tabsThreads: "スレッド",
  tabsChat: "会話",
  usage: "アカウントとクォータ",
  recentThreads: "最近",
  archivedThreads: "アーカイブ済み",
  allWorkspaces: "すべてのワークスペース",
  defaultWorkspace: "ワークスペース",
  workspaceDir: "ワークスペース / プロジェクト",
  workspacePlaceholder: "ワークスペースのパス…",
  projectsLabel: "プロジェクト",
  searchPlaceholder: "スレッドを検索…",
  loadingThreads: "スレッドを読み込み中…",
  loadingThread: "会話を読み込み中…",
  loadingUsage: "Antigravity の状態を確認中…",
  noThreads: "スレッドはまだありません。",
  loadMore: "さらに表示",
  loadEarlier: "以前のターンを読み込む",
  earlierTurnsSuffix: "件前",
  emptyThreadHistory: "この会話にはまだメッセージがありません。",
  stepsGroupLabel: "ステップ",
  commandsCountLabel: "コマンド",
  filesCountLabel: "ファイル",
  toolsCountLabel: "ツール",
  reasoningCountLabel: "思考",
  webSearchesCountLabel: "検索",
  subagentsCountLabel: "サブエージェント",
  untitledThread: "無題のスレッド",
  moreActions: "その他の操作",
  rename: "名前を変更",
  renamePlaceholder: "スレッド名",
  pin: "ピン留め",
  unpin: "ピン留め解除",
  archive: "アーカイブ",
  unarchive: "アーカイブ解除",
  deleteAction: "削除",
  save: "保存",
  cancel: "キャンセル",
  send: "送信",
  stop: "停止",
  hubPromptPlaceholder: "新しい Antigravity の会話を開始…",
  threadPromptPlaceholder: "続けてメッセージを送信…",
  offlineComposerPlaceholder:
    "メッセージを送信するにはこのデバイスで Antigravity アプリを開いてください…",
  composerOptions: "モデルとオプション",
  modelLabel: "モデル",
  defaultOption: "デフォルト",
  daemonOnline: "デーモン稼働中",
  daemonOffline: "デーモン停止中",
  offlineBanner:
    "Antigravity デーモンがオフラインです。ローカルの SQLite / 記録履歴を表示しています。新規送信するには Antigravity アプリを起動してください。",
  overviewFailed: "ローカルの Antigravity 環境を確認できませんでした。",
  statusIdle: "待機",
  statusRunning: "実行中",
  statusWaiting: "承認待ち",
  statusCancelling: "キャンセル中",
  billingPaygo: "GCP 従量課金",
  billingSubscription: "サブスクリプション",
  billingCredits: "クレジット",
  billingUnknown: "ローカル",
  paygoNoBucketNote: "GCP 従量課金（固定ウィンドウのクォータ制限なし）",
  usageTrends: "14日統計",
  hideTrends: "統計を閉じる",
  recent14Days: "過去 14 日間（ローカル）",
  localThreads: "件のスレッド",
  tokensLabel: "tokens",
  peakDaily: "ピーク",
  dailyUsageTitle: "過去 14 日間のローカルトークン使用量",
  promptCredits: "Prompt クレジット",
  flowCredits: "Flow クレジット",
  usedSuffix: "使用済み",
  remainingSuffix: "残り",
  resetsAt: "リセット",
  updatedAt: "更新",
  contextLabel: "コンテキスト",
  reasoningTitle: "思考",
  commandTitle: "コマンド",
  fileViewTitle: "ファイル閲覧",
  codeEditTitle: "編集",
  webSearchTitle: "Web 検索",
  questionTitle: "質問",
  subagentTitle: "サブエージェント",
  toolTitle: "ツール",
  systemTitle: "システム",
  errorTitle: "エラー",
  approvalRequired: "対応が必要",
  approvalCommand: "コマンド実行",
  approvalPermission: "権限",
  approvalFilePermission: "ファイル権限",
  approvalMcp: "MCP ツール",
  approvalQuestion: "質問",
  approvalGeneric: "承認",
  approvalBrowserSetup: "ブラウザ設定",
  openInAntigravityHint:
    "この手順はデバイス上の Antigravity アプリでブラウザ設定を完了する必要があります。",
  allowOnce: "許可",
  allowConversation: "このスレッドで許可",
  allowWorkspace: "ワークスペースで許可",
  decline: "拒否",
  submitAnswers: "送信",
  answerPlaceholder: "回答を入力…",
  commandOverridePlaceholder: "任意：編集後のコマンド…",
  offlineHistoryNotice: "オフラインのローカル履歴を表示中（デーモン停止中）。",
  justNow: "たった今",
  minutesAgo: (count) => `${count}分前`,
  hoursAgo: (count) => `${count}時間前`,
  daysAgo: (count) => `${count}日前`,
  settingsTitle: "Antigravity",
  settingsSubtitle:
    "このデバイス上の Antigravity Hub/LS デーモンと SQLite 履歴へのローカル優先接続。",
  settingsDaemonSection: "ローカルデーモン",
  settingsDaemonReady: "接続済み",
  settingsDaemonOffline: "オフライン",
  settingsChecking: "デーモンを確認中…",
  settingsOfflineHint:
    "このデバイスで Antigravity アプリまたは IDE を起動し、~/.gemini/antigravity/daemon にデスクリプタが作成されるようにしてください。",
  settingsHomesSection: "検出されたホーム",
  settingsHomesEmpty: "Antigravity ホームディレクトリが見つかりません。",
  settingsDefaultBadge: "デフォルト",
  settingsProjectsSection: "設定済みプロジェクト",
  settingsProjectsEmpty:
    "~/.gemini/config/projects にプロジェクトが見つかりません。",
  settingsUserConfigSection: "Antigravity 設定",
  settingsOfflineStoreReady: "SQLite 履歴利用可能",
};

export function labels(locale: string | undefined): AntigravityLabels {
  const normalized = (locale ?? "en").toLowerCase();
  if (normalized.startsWith("zh")) return zh;
  if (normalized.startsWith("ja")) return ja;
  return en;
}

export function homeKindLabel(
  copy: AntigravityLabels,
  kind: AntigravityHomeKind,
): string {
  switch (kind) {
    case "ide":
      return copy.homeIDE;
    case "insiders":
      return copy.homeInsiders;
    case "custom":
      return copy.homeCustom;
    case "wsl":
      return copy.homeWSL;
    default:
      return copy.homeDefault;
  }
}

export function runStateLabel(
  copy: AntigravityLabels,
  state: AntigravityRunState,
): string {
  switch (state) {
    case "running":
      return copy.statusRunning;
    case "waiting":
      return copy.statusWaiting;
    case "cancelling":
      return copy.statusCancelling;
    default:
      return copy.statusIdle;
  }
}

export function billingModeLabel(
  copy: AntigravityLabels,
  mode: AntigravityBillingMode,
): string {
  switch (mode) {
    case "gcp_paygo":
      return copy.billingPaygo;
    case "subscription":
      return copy.billingSubscription;
    case "credits":
      return copy.billingCredits;
    default:
      return copy.billingUnknown;
  }
}

export function formatPlanBadge(
  copy: AntigravityLabels,
  status: AntigravityAccountStatus,
): string {
  if (status.planName) return status.planName;
  if (status.account.tierName) return status.account.tierName;
  return billingModeLabel(copy, status.billingMode);
}

export function formatPercent(value: number): string {
  if (!Number.isFinite(value)) return "—";
  return `${Math.round(Math.max(0, Math.min(100, value)))}%`;
}

export function formatTokens(tokens: number): string {
  if (!Number.isFinite(tokens) || tokens <= 0) return "0";
  if (tokens >= 1_000_000) return `${(tokens / 1_000_000).toFixed(1)}M`;
  if (tokens >= 1_000) return `${(tokens / 1_000).toFixed(1)}K`;
  return String(Math.round(tokens));
}

export function folderBaseName(rawPath: string): string {
  const trimmed = rawPath.replace(/[\\/]+$/, "");
  if (!trimmed) return rawPath;
  const parts = trimmed.split(/[\\/]/);
  return parts[parts.length - 1] || trimmed;
}

export function shortWorkspacePath(rawPath: string): string {
  const trimmed = rawPath.replace(/[\\/]+$/, "");
  const parts = trimmed.split(/[\\/]/).filter(Boolean);
  if (parts.length <= 2) return trimmed;
  return `…/${parts.slice(-2).join("/")}`;
}

export function formatRelativeTime(
  copy: AntigravityLabels,
  iso: string | undefined,
): string {
  if (!iso) return "";
  const parsed = Date.parse(iso);
  if (Number.isNaN(parsed)) return "";
  const diffMs = Math.max(0, Date.now() - parsed);
  const minutes = Math.floor(diffMs / 60_000);
  if (minutes < 1) return copy.justNow;
  if (minutes < 60) return copy.minutesAgo(minutes);
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return copy.hoursAgo(hours);
  const days = Math.floor(hours / 24);
  return copy.daysAgo(days);
}

export function formatClockTime(iso: string | undefined): string {
  if (!iso) return "";
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) return "";
  return parsed.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
}
