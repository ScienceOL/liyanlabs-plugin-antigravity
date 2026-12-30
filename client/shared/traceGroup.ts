import type { AntigravityThreadItem } from "./contract";

export const TRACE_GROUP_THRESHOLD = 4;

export type RenderSegment =
  | { kind: "item"; item: AntigravityThreadItem }
  | { kind: "trace_group"; id: string; items: AntigravityThreadItem[] };

function isPrimaryItem(item: AntigravityThreadItem): boolean {
  return (
    item.kind === "user_message" ||
    item.kind === "assistant_message" ||
    item.kind === "error"
  );
}

export function groupTurnItems(
  items: readonly AntigravityThreadItem[],
): RenderSegment[] {
  const segments: RenderSegment[] = [];
  let pendingTraces: AntigravityThreadItem[] = [];

  const flushTraces = () => {
    if (pendingTraces.length === 0) return;
    if (pendingTraces.length >= TRACE_GROUP_THRESHOLD) {
      segments.push({
        kind: "trace_group",
        id: `group-${pendingTraces[0].id}-${pendingTraces.length}`,
        items: pendingTraces,
      });
    } else {
      for (const item of pendingTraces) {
        segments.push({ kind: "item", item });
      }
    }
    pendingTraces = [];
  };

  for (const item of items) {
    if (isPrimaryItem(item)) {
      flushTraces();
      segments.push({ kind: "item", item });
    } else {
      pendingTraces.push(item);
    }
  }
  flushTraces();
  return segments;
}

export interface TraceGroupCounts {
  commands: number;
  files: number;
  tools: number;
  reasoning: number;
  webSearches: number;
  subagents: number;
}

export function summarizeTraceGroupCounts(
  items: readonly AntigravityThreadItem[],
): TraceGroupCounts {
  const counts: TraceGroupCounts = {
    commands: 0,
    files: 0,
    tools: 0,
    reasoning: 0,
    webSearches: 0,
    subagents: 0,
  };
  for (const item of items) {
    switch (item.kind) {
      case "command":
        counts.commands += 1;
        break;
      case "code_edit":
      case "file_view":
        counts.files += 1;
        break;
      case "reasoning":
        counts.reasoning += 1;
        break;
      case "web_search":
        counts.webSearches += 1;
        break;
      case "subagent":
        counts.subagents += 1;
        break;
      default:
        counts.tools += 1;
        break;
    }
  }
  return counts;
}

export interface TraceGroupLabels {
  commandsCountLabel: string;
  filesCountLabel: string;
  toolsCountLabel: string;
  reasoningCountLabel: string;
  webSearchesCountLabel: string;
  subagentsCountLabel: string;
}

export function formatTraceGroupSummary(
  items: readonly AntigravityThreadItem[],
  labels: TraceGroupLabels,
): string {
  const counts = summarizeTraceGroupCounts(items);
  const parts: string[] = [];
  if (counts.commands > 0) parts.push(`${counts.commands} ${labels.commandsCountLabel}`);
  if (counts.files > 0) parts.push(`${counts.files} ${labels.filesCountLabel}`);
  if (counts.webSearches > 0) parts.push(`${counts.webSearches} ${labels.webSearchesCountLabel}`);
  if (counts.subagents > 0) parts.push(`${counts.subagents} ${labels.subagentsCountLabel}`);
  if (counts.tools > 0) parts.push(`${counts.tools} ${labels.toolsCountLabel}`);
  if (counts.reasoning > 0) parts.push(`${counts.reasoning} ${labels.reasoningCountLabel}`);
  return parts.join(" · ");
}

export function formatStructuredDetail(value: unknown): string {
  if (typeof value === "string") {
    const trimmed = value.trim();
    if (
      (trimmed.startsWith("{") && trimmed.endsWith("}")) ||
      (trimmed.startsWith("[") && trimmed.endsWith("]"))
    ) {
      try {
        return JSON.stringify(JSON.parse(trimmed), null, 2);
      } catch {
        return value;
      }
    }
    return value;
  }
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

export function extractToolArgumentPreview(args: unknown): string {
  let obj: Record<string, unknown> | null = null;
  if (typeof args === "string") {
    const trimmed = args.trim();
    if (trimmed.startsWith("{") && trimmed.endsWith("}")) {
      try {
        const parsed = JSON.parse(trimmed);
        if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
          obj = parsed as Record<string, unknown>;
        }
      } catch {
        return trimmed.replace(/\s+/g, " ").slice(0, 80);
      }
    } else {
      return trimmed.replace(/\s+/g, " ").slice(0, 80);
    }
  } else if (args && typeof args === "object" && !Array.isArray(args)) {
    obj = args as Record<string, unknown>;
  }
  if (!obj) return "";
  const priorityKeys = [
    "cmd",
    "command",
    "path",
    "file_path",
    "file",
    "query",
    "q",
    "url",
    "pattern",
    "description",
    "prompt",
    "task",
    "name",
  ];
  for (const key of priorityKeys) {
    const val = obj[key];
    if (typeof val === "string" && val.trim()) {
      return val.replace(/\s+/g, " ").trim().slice(0, 80);
    }
  }
  for (const val of Object.values(obj)) {
    if (typeof val === "string" && val.trim()) {
      return val.replace(/\s+/g, " ").trim().slice(0, 80);
    }
  }
  return "";
}

export function singleLinePreview(text: string | undefined): string {
  if (!text) return "";
  return text.replace(/\s+/g, " ").trim();
}

export function formatToolPreview(item: AntigravityThreadItem): string {
  const argPreview = extractToolArgumentPreview(item.arguments);
  const titleText = singleLinePreview(item.title);
  const summaryText = singleLinePreview(item.summary);
  if (titleText && argPreview) return `${titleText} · ${argPreview}`;
  if (titleText && summaryText && summaryText !== titleText) {
    return `${titleText} · ${summaryText}`;
  }
  return titleText || argPreview || summaryText;
}

export function formatFileViewSummary(
  fileLabel: string | undefined,
  summary: string | undefined,
): string {
  const cleanSummary = singleLinePreview(summary);
  if (fileLabel && cleanSummary && !fileLabel.includes(cleanSummary)) {
    return `${fileLabel} (${cleanSummary})`;
  }
  return fileLabel || cleanSummary;
}

export function formatSubagentPreview(item: AntigravityThreadItem): string {
  if (item.title && item.title !== "Subagent") {
    return singleLinePreview(
      item.summary ? `${item.title} · ${item.summary}` : item.title,
    );
  }
  return singleLinePreview(item.summary ?? item.title ?? item.text);
}
