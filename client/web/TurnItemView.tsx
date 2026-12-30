import { useState, type ReactNode } from "react";
import type { AntigravityThreadItem } from "../shared/contract";
import {
  formatFileViewSummary,
  formatStructuredDetail,
  formatSubagentPreview,
  formatToolPreview,
  formatTraceGroupSummary,
  singleLinePreview,
} from "../shared/traceGroup";
import { folderBaseName, type AntigravityLabels } from "../shared/translations";
import { MarkdownText } from "./MarkdownText";

interface TurnItemViewProps {
  item: AntigravityThreadItem;
  copy: AntigravityLabels;
}

function DiffBlock({ diff }: { diff: string }) {
  const lines = diff.split("\n");
  return (
    <pre className="ag-plugin-diff ag-plugin-mono">
      {lines.map((line, index) => {
        const diffKind =
          line.startsWith("+") && !line.startsWith("+++")
            ? "add"
            : line.startsWith("-") && !line.startsWith("---")
              ? "del"
              : line.startsWith("@@") || line.startsWith("*** ")
                ? "hunk"
                : undefined;
        return (
          <span key={index} className="ag-plugin-diff-line" data-diff={diffKind}>
            {line}
            {index < lines.length - 1 ? "\n" : ""}
          </span>
        );
      })}
    </pre>
  );
}

function TraceDisclosure({
  kind,
  summary,
  monoSummary,
  badge,
  badgeTone,
  monoBadge,
  children,
}: {
  kind: string;
  summary?: string;
  monoSummary?: boolean;
  badge?: string;
  badgeTone?: "ok" | "error" | "busy";
  monoBadge?: boolean;
  children?: ReactNode;
}) {
  const [expanded, setExpanded] = useState(false);
  const expandable = Boolean(children);

  if (!expandable) {
    return (
      <div className="ag-plugin-trace">
        <div className="ag-plugin-trace-static">
          <span className="ag-plugin-trace-dot" aria-hidden>
            •
          </span>
          <span className="ag-plugin-trace-kind">{kind}</span>
          {summary ? (
            <span
              className={
                monoSummary
                  ? "ag-plugin-trace-summary ag-plugin-mono"
                  : "ag-plugin-trace-summary"
              }
            >
              {summary}
            </span>
          ) : null}
          {badge ? (
            <span
              className={
                monoBadge
                  ? "ag-plugin-trace-exit ag-plugin-mono"
                  : "ag-plugin-trace-exit"
              }
              data-tone={badgeTone}
            >
              {badge}
            </span>
          ) : null}
        </div>
      </div>
    );
  }

  return (
    <div className="ag-plugin-trace">
      <button
        type="button"
        className="ag-plugin-trace-trigger"
        aria-expanded={expanded}
        onClick={() => setExpanded((current) => !current)}
      >
        <span className="ag-plugin-trace-chev" aria-hidden>
          ▸
        </span>
        <span className="ag-plugin-trace-kind">{kind}</span>
        {summary ? (
          <span
            className={
              monoSummary
                ? "ag-plugin-trace-summary ag-plugin-mono"
                : "ag-plugin-trace-summary"
            }
          >
            {summary}
          </span>
        ) : null}
        {badge ? (
          <span
            className={
              monoBadge
                ? "ag-plugin-trace-exit ag-plugin-mono"
                : "ag-plugin-trace-exit"
            }
            data-tone={badgeTone}
          >
            {badge}
          </span>
        ) : null}
      </button>
      {expanded ? (
        <div className="ag-plugin-trace-body">{children}</div>
      ) : null}
    </div>
  );
}

export function TraceGroupView({
  items,
  copy,
}: {
  items: readonly AntigravityThreadItem[];
  copy: AntigravityLabels;
}) {
  const [expanded, setExpanded] = useState(false);
  const summary = formatTraceGroupSummary(items, copy);
  return (
    <div className="ag-plugin-trace-group">
      <button
        type="button"
        className="ag-plugin-trace-trigger"
        aria-expanded={expanded}
        onClick={() => setExpanded((current) => !current)}
      >
        <span className="ag-plugin-trace-chev" aria-hidden>
          ▸
        </span>
        <span className="ag-plugin-trace-kind">
          {items.length} {copy.stepsGroupLabel}
        </span>
        {summary ? (
          <span className="ag-plugin-trace-summary">{summary}</span>
        ) : null}
      </button>
      {expanded ? (
        <div className="ag-plugin-trace-group-list">
          {items.map((item) => (
            <TurnItemView key={item.id} item={item} copy={copy} />
          ))}
        </div>
      ) : null}
    </div>
  );
}

export function TurnItemView({ item, copy }: TurnItemViewProps) {
  if (item.kind === "user_message") {
    return (
      <div className="ag-plugin-bubble-user" data-role="user">
        {item.text ?? ""}
      </div>
    );
  }

  if (item.kind === "assistant_message") {
    return (
      <div className="ag-plugin-prose" data-role="assistant">
        <MarkdownText text={item.text ?? ""} />
      </div>
    );
  }

  if (item.kind === "error") {
    return (
      <div className="ag-plugin-error-card" role="alert">
        <strong>{copy.errorTitle}: </strong>
        {item.text ?? item.summary ?? ""}
      </div>
    );
  }

  if (item.kind === "reasoning") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.reasoningTitle}
        summary={singleLinePreview(item.summary ?? body)}
      >
        {body ? (
          <div className="ag-plugin-prose-note">
            <MarkdownText text={body} />
          </div>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "command") {
    const exitTone =
      item.exitCode === undefined
        ? item.status === "done" || item.status === "completed"
          ? "ok"
          : "busy"
        : item.exitCode === 0
          ? "ok"
          : "error";
    const exitBadge =
      item.exitCode !== undefined
        ? item.exitCode === 0
          ? "✓ 0"
          : `✕ ${item.exitCode}`
        : item.status || "…";
    const hasDetails = Boolean(item.command || item.cwd || item.output);
    return (
      <TraceDisclosure
        kind={copy.commandTitle}
        summary={singleLinePreview(item.command ?? item.title)}
        monoSummary
        badge={exitBadge}
        badgeTone={exitTone}
        monoBadge
      >
        {hasDetails ? (
          <>
            {item.command ? (
              <pre className="ag-plugin-codeblock ag-plugin-mono">
                $ {item.command}
              </pre>
            ) : null}
            {item.cwd ? (
              <span
                className="ag-plugin-muted ag-plugin-mono"
                style={{ fontSize: 11.5 }}
              >
                {item.cwd}
              </span>
            ) : null}
            {item.output ? (
              <pre className="ag-plugin-codeblock ag-plugin-mono">
                {item.output}
              </pre>
            ) : null}
          </>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "code_edit") {
    const diffStat =
      item.additions !== undefined || item.deletions !== undefined
        ? `+${item.additions ?? 0} -${item.deletions ?? 0}`
        : item.summary || undefined;
    const hasDetails = Boolean(
      item.diff || item.text || item.output || item.filePath,
    );
    return (
      <TraceDisclosure
        kind={copy.codeEditTitle}
        summary={item.filePath ? folderBaseName(item.filePath) : item.title}
        monoSummary
        badge={diffStat}
        monoBadge
      >
        {hasDetails ? (
          <>
            {item.filePath ? (
              <span
                className="ag-plugin-muted ag-plugin-mono"
                style={{ fontSize: 11.5 }}
              >
                {item.filePath}
              </span>
            ) : null}
            {item.diff ? (
              <DiffBlock diff={item.diff} />
            ) : item.text ? (
              <pre className="ag-plugin-codeblock">{item.text}</pre>
            ) : item.output ? (
              <pre className="ag-plugin-codeblock ag-plugin-mono">
                {item.output}
              </pre>
            ) : null}
          </>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "file_view") {
    const body = item.text ?? item.output ?? "";
    const fileLabel = item.filePath ? folderBaseName(item.filePath) : item.title;
    const summaryLabel = formatFileViewSummary(fileLabel, item.summary);
    return (
      <TraceDisclosure
        kind={copy.fileViewTitle}
        summary={summaryLabel}
        monoSummary
      >
        {item.filePath || body ? (
          <>
            {item.filePath ? (
              <span
                className="ag-plugin-muted ag-plugin-mono"
                style={{ fontSize: 11.5 }}
              >
                {item.filePath}
                {item.summary ? ` · ${item.summary}` : ""}
              </span>
            ) : null}
            {body ? (
              <pre className="ag-plugin-codeblock ag-plugin-mono">{body}</pre>
            ) : null}
          </>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "web_search") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.webSearchTitle}
        summary={singleLinePreview(item.query ?? item.title ?? body)}
      >
        {body ? (
          <div className="ag-plugin-prose-note">
            <MarkdownText text={body} />
          </div>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "question") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.questionTitle}
        summary={singleLinePreview(item.title ?? body)}
      >
        {body ? (
          <div className="ag-plugin-prose-note">
            <MarkdownText text={body} />
          </div>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "subagent") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.subagentTitle}
        summary={formatSubagentPreview(item)}
        badge={item.status}
      >
        {body ? (
          <div className="ag-plugin-prose-note">
            <MarkdownText text={body} />
          </div>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "system") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.systemTitle}
        summary={singleLinePreview(item.summary ?? body ?? item.title)}
      >
        {body ? <pre className="ag-plugin-codeblock">{body}</pre> : undefined}
      </TraceDisclosure>
    );
  }

  const toolPreview = formatToolPreview(item);
  const hasDetails =
    item.arguments !== undefined ||
    item.result !== undefined ||
    Boolean(item.text || item.output);
  return (
    <TraceDisclosure
      kind={copy.toolTitle}
      summary={toolPreview}
      monoSummary
      badge={item.status}
    >
      {hasDetails ? (
        <>
          {item.arguments !== undefined ? (
            <pre className="ag-plugin-codeblock ag-plugin-mono">
              {formatStructuredDetail(item.arguments)}
            </pre>
          ) : null}
          {item.result !== undefined ? (
            <pre className="ag-plugin-codeblock ag-plugin-mono">
              {formatStructuredDetail(item.result)}
            </pre>
          ) : null}
          {item.text ? (
            <div className="ag-plugin-prose-note">
              <MarkdownText text={item.text} />
            </div>
          ) : null}
          {item.output ? (
            <pre className="ag-plugin-codeblock ag-plugin-mono">
              {item.output}
            </pre>
          ) : null}
        </>
      ) : undefined}
    </TraceDisclosure>
  );
}
