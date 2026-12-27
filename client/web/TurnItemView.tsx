import { useState, type ReactNode } from "react";
import type { AntigravityThreadItem } from "../shared/contract";
import { folderBaseName, type AntigravityLabels } from "../shared/translations";

interface TurnItemViewProps {
  item: AntigravityThreadItem;
  copy: AntigravityLabels;
}

function formatStructured(value: unknown): string {
  if (typeof value === "string") return value;
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
}

function singleLinePreview(text: string | undefined): string {
  if (!text) return "";
  return text.replace(/\s+/g, " ").trim();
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
  return (
    <div className="ag-plugin-trace">
      <button
        type="button"
        className="ag-plugin-trace-trigger"
        aria-expanded={expanded}
        onClick={() => expandable && setExpanded((current) => !current)}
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
      {expanded && expandable ? (
        <div className="ag-plugin-trace-body">{children}</div>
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
        {item.text ?? ""}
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
        {body ? <pre className="ag-plugin-codeblock">{body}</pre> : undefined}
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
        : undefined;
    const hasDetails = Boolean(item.diff || item.text || item.filePath);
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
              <pre className="ag-plugin-diff ag-plugin-mono">{item.diff}</pre>
            ) : item.text ? (
              <pre className="ag-plugin-codeblock">{item.text}</pre>
            ) : null}
          </>
        ) : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "file_view") {
    const body = item.text ?? item.output ?? "";
    return (
      <TraceDisclosure
        kind={copy.fileViewTitle}
        summary={item.filePath ? folderBaseName(item.filePath) : item.title}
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
        {body ? <pre className="ag-plugin-codeblock">{body}</pre> : undefined}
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
        {body ? <pre className="ag-plugin-codeblock">{body}</pre> : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "subagent") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.subagentTitle}
        summary={singleLinePreview(item.title ?? body)}
        badge={item.status}
      >
        {body ? <pre className="ag-plugin-codeblock">{body}</pre> : undefined}
      </TraceDisclosure>
    );
  }

  if (item.kind === "system") {
    const body = item.text ?? item.summary ?? "";
    return (
      <TraceDisclosure
        kind={copy.systemTitle}
        summary={singleLinePreview(item.title ?? body)}
      >
        {body ? <pre className="ag-plugin-codeblock">{body}</pre> : undefined}
      </TraceDisclosure>
    );
  }

  const hasDetails =
    item.arguments !== undefined ||
    item.result !== undefined ||
    Boolean(item.text || item.output);
  return (
    <TraceDisclosure
      kind={copy.toolTitle}
      summary={singleLinePreview(item.title ?? item.summary)}
      monoSummary
      badge={item.status}
    >
      {hasDetails ? (
        <>
          {item.arguments !== undefined ? (
            <pre className="ag-plugin-codeblock ag-plugin-mono">
              {formatStructured(item.arguments)}
            </pre>
          ) : null}
          {item.result !== undefined ? (
            <pre className="ag-plugin-codeblock ag-plugin-mono">
              {formatStructured(item.result)}
            </pre>
          ) : null}
          {item.text ? (
            <pre className="ag-plugin-codeblock">{item.text}</pre>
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
