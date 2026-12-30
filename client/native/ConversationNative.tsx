import { useEffect, useMemo, useRef, useState } from "react";
import {
  Button,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
  type ScrollViewHandle,
} from "@liyanlabs/plugin-ui";
import type { AntigravityThreadItem } from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  formatFileViewSummary,
  formatStructuredDetail,
  formatSubagentPreview,
  formatToolPreview,
  formatTraceGroupSummary,
  groupTurnItems,
  singleLinePreview,
} from "../shared/traceGroup";
import {
  folderBaseName,
  runStateLabel,
  type AntigravityLabels,
} from "../shared/translations";
import { ApprovalCardNative } from "./ApprovalCardNative";
import { ComposerNative } from "./ComposerNative";
import { MarkdownNative } from "./MarkdownNative";

interface ConversationNativeProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
}

function kindLabelFor(
  copy: AntigravityLabels,
  kind: AntigravityThreadItem["kind"],
): string {
  switch (kind) {
    case "reasoning":
      return copy.reasoningTitle;
    case "command":
      return copy.commandTitle;
    case "file_view":
      return copy.fileViewTitle;
    case "code_edit":
      return copy.codeEditTitle;
    case "web_search":
      return copy.webSearchTitle;
    case "question":
      return copy.questionTitle;
    case "subagent":
      return copy.subagentTitle;
    case "system":
      return copy.systemTitle;
    default:
      return copy.toolTitle;
  }
}

function isProseTrace(kind: AntigravityThreadItem["kind"]): boolean {
  return (
    kind === "reasoning" ||
    kind === "web_search" ||
    kind === "question" ||
    kind === "subagent"
  );
}

function isMonoPreviewKind(kind: AntigravityThreadItem["kind"]): boolean {
  return (
    kind === "command" ||
    kind === "code_edit" ||
    kind === "file_view" ||
    kind === "tool"
  );
}

function formatNativePreview(item: AntigravityThreadItem): string {
  if (item.kind === "command") {
    return singleLinePreview(item.command ?? item.title);
  }
  if (item.kind === "file_view") {
    const base = item.filePath ? folderBaseName(item.filePath) : item.title;
    return formatFileViewSummary(base, item.summary);
  }
  if (item.kind === "code_edit") {
    return item.filePath ? folderBaseName(item.filePath) : (item.title ?? "");
  }
  if (item.kind === "web_search") {
    return singleLinePreview(item.query ?? item.title ?? item.summary);
  }
  if (item.kind === "reasoning") {
    return singleLinePreview(item.summary ?? item.text);
  }
  if (item.kind === "subagent") {
    return formatSubagentPreview(item);
  }
  if (item.kind === "tool") {
    return formatToolPreview(item);
  }
  return singleLinePreview(item.summary ?? item.text ?? item.title);
}

function formatNativeDetailBody(item: AntigravityThreadItem): string {
  if (item.kind === "command") {
    return [
      item.command ? `$ ${item.command}` : "",
      item.cwd ?? "",
      item.output ?? "",
    ]
      .filter(Boolean)
      .join("\n");
  }
  if (item.kind === "tool") {
    return [
      item.arguments !== undefined ? formatStructuredDetail(item.arguments) : "",
      item.result !== undefined ? formatStructuredDetail(item.result) : "",
      item.text ?? "",
      item.output ?? "",
    ]
      .filter(Boolean)
      .join("\n");
  }
  if (item.kind === "file_view") {
    return [
      item.filePath
        ? item.summary
          ? `${item.filePath} · ${item.summary}`
          : item.filePath
        : "",
      item.text ?? item.output ?? "",
    ]
      .filter(Boolean)
      .join("\n");
  }
  return [
    item.filePath ?? "",
    item.diff ?? item.output ?? item.text ?? item.summary ?? "",
  ]
    .filter(Boolean)
    .join("\n");
}

function TurnItemNative({
  item,
  copy,
}: {
  item: AntigravityThreadItem;
  copy: AntigravityLabels;
}) {
  const { colors } = useThemeColors();
  const [expanded, setExpanded] = useState(false);

  if (item.kind === "user_message") {
    return (
      <View
        style={[
          styles.userBubble,
          {
            backgroundColor: colors.surfaceRaised,
            borderColor: colors.separator,
          },
        ]}
      >
        <Text selectable style={[typography.body, { color: colors.text }]}>
          {item.text ?? ""}
        </Text>
      </View>
    );
  }

  if (item.kind === "assistant_message") {
    return <MarkdownNative text={item.text ?? ""} />;
  }

  if (item.kind === "error") {
    return (
      <View
        style={[
          styles.errorCard,
          { backgroundColor: colors.surfaceRaised, borderColor: colors.error },
        ]}
      >
        <Text selectable style={[typography.caption, { color: colors.error }]}>
          {copy.errorTitle}: {item.text ?? item.summary ?? ""}
        </Text>
      </View>
    );
  }

  const kindLabel = kindLabelFor(copy, item.kind);
  const previewText = formatNativePreview(item);
  const detailBody = formatNativeDetailBody(item);
  const expandable = Boolean(detailBody);

  const statusText =
    item.kind === "command" && item.exitCode !== undefined
      ? item.exitCode === 0
        ? "✓ 0"
        : `✕ ${item.exitCode}`
      : item.kind === "code_edit" &&
          (item.additions !== undefined || item.deletions !== undefined)
        ? `+${item.additions ?? 0} -${item.deletions ?? 0}`
        : (item.status ?? "");

  const previewStyle = isMonoPreviewKind(item.kind)
    ? [typography.footnote, styles.tracePreviewMono, { color: colors.textTertiary }]
    : [typography.footnote, styles.tracePreviewProse, { color: colors.textTertiary }];

  const headerContent = (
    <>
      <Text style={[typography.caption, { color: colors.textTertiary }]}>
        {expandable ? (expanded ? "▾" : "▸") : "•"}
      </Text>
      <Text style={[typography.caption, { color: colors.textSecondary }]}>
        {kindLabel}
      </Text>
      {previewText ? (
        <Text numberOfLines={1} style={previewStyle}>
          {previewText}
        </Text>
      ) : null}
      {statusText ? (
        <Text
          style={[
            typography.footnote,
            {
              color:
                item.kind === "command" && item.exitCode === 0
                  ? colors.success
                  : item.kind === "command" &&
                      item.exitCode !== undefined &&
                      item.exitCode !== 0
                    ? colors.error
                    : colors.textTertiary,
            },
          ]}
        >
          {statusText}
        </Text>
      ) : null}
    </>
  );

  return (
    <View style={styles.smallGap}>
      {expandable ? (
        <Pressable
          accessibilityRole="button"
          onPress={() => setExpanded((current) => !current)}
          style={styles.traceTrigger}
        >
          {headerContent}
        </Pressable>
      ) : (
        <View style={styles.traceTrigger}>{headerContent}</View>
      )}

      {expanded && detailBody ? (
        isProseTrace(item.kind) ? (
          <View
            style={[
              styles.proseNote,
              {
                backgroundColor: colors.surfaceRaised,
                borderColor: colors.separator,
              },
            ]}
          >
            <MarkdownNative text={detailBody} />
          </View>
        ) : (
          <Text
            selectable
            style={[
              styles.code,
              {
                backgroundColor: colors.surfaceRaised,
                borderColor: colors.separator,
                color: colors.textSecondary,
              },
            ]}
          >
            {detailBody}
          </Text>
        )
      ) : null}
    </View>
  );
}

function TraceGroupNative({
  items,
  copy,
}: {
  items: readonly AntigravityThreadItem[];
  copy: AntigravityLabels;
}) {
  const { colors } = useThemeColors();
  const [expanded, setExpanded] = useState(false);
  const summary = useMemo(
    () => formatTraceGroupSummary(items, copy),
    [items, copy],
  );

  return (
    <View style={styles.smallGap}>
      <Pressable
        accessibilityRole="button"
        onPress={() => setExpanded((current) => !current)}
        style={styles.traceTrigger}
      >
        <Text style={[typography.caption, { color: colors.textTertiary }]}>
          {expanded ? "▾" : "▸"}
        </Text>
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {items.length} {copy.stepsGroupLabel}
        </Text>
        {summary ? (
          <Text
            numberOfLines={1}
            style={[
              typography.footnote,
              styles.tracePreviewProse,
              { color: colors.textTertiary },
            ]}
          >
            {summary}
          </Text>
        ) : null}
      </Pressable>
      {expanded ? (
        <View style={[styles.groupList, { borderLeftColor: colors.separator }]}>
          {items.map((item) => (
            <TurnItemNative key={item.id} item={item} copy={copy} />
          ))}
        </View>
      ) : null}
    </View>
  );
}

export function ConversationNative({ model, copy }: ConversationNativeProps) {
  const { colors } = useThemeColors();
  const threadRead = model.conversation.threadRead;
  const scrollRef = useRef<ScrollViewHandle | null>(null);
  const lastScrolledThreadRef = useRef<string | null>(null);
  const threadId = threadRead?.thread.id ?? null;
  const turns = threadRead?.turns ?? [];

  useEffect(() => {
    if (!threadId || turns.length === 0) return;
    if (lastScrolledThreadRef.current === threadId) return;
    lastScrolledThreadRef.current = threadId;
    const timer = setTimeout(() => {
      scrollRef.current?.scrollToEnd?.({ animated: false });
    }, 30);
    return () => clearTimeout(timer);
  }, [threadId, turns.length]);

  const remainingEarlier =
    threadRead && threadRead.hasMore
      ? Math.max(0, threadRead.turnOffset)
      : 0;

  return (
    <View style={styles.fill}>
      <ScrollView
        ref={scrollRef}
        style={styles.fill}
        contentContainerStyle={styles.content}
        keyboardShouldPersistTaps="handled"
        automaticallyAdjustKeyboardInsets
      >
        {model.conversation.loading && !threadRead ? (
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.loadingThread}
          </Text>
        ) : null}

        {threadRead?.source === "transcript" ? (
          <Text style={[typography.caption, { color: colors.warning }]}>
            {copy.offlineHistoryNotice}
          </Text>
        ) : null}

        {threadRead?.hasMore ? (
          <Button
            size="sm"
            variant="ghost"
            loading={model.conversation.loadingEarlier}
            onPress={() => void model.conversation.loadEarlierTurns()}
          >
            {remainingEarlier > 0
              ? `${copy.loadEarlier} (${remainingEarlier} ${copy.earlierTurnsSuffix})`
              : copy.loadEarlier}
          </Button>
        ) : null}

        {threadRead &&
        !model.conversation.loading &&
        turns.length === 0 &&
        threadRead.pendingApprovals.length === 0 ? (
          <Text
            style={[
              typography.caption,
              styles.emptyState,
              { color: colors.textTertiary },
            ]}
          >
            {copy.emptyThreadHistory}
          </Text>
        ) : null}

        {turns.map((turn) => {
          const segments = groupTurnItems(turn.items);
          return (
            <View key={turn.id} style={styles.sectionGap}>
              {segments.map((segment) =>
                segment.kind === "trace_group" ? (
                  <TraceGroupNative
                    key={segment.id}
                    items={segment.items}
                    copy={copy}
                  />
                ) : (
                  <TurnItemNative
                    key={segment.item.id}
                    item={segment.item}
                    copy={copy}
                  />
                ),
              )}
              {turn.status === "running" || turn.status === "cancelling" ? (
                <Text
                  style={[typography.footnote, { color: colors.textTertiary }]}
                >
                  {runStateLabel(
                    copy,
                    turn.status === "cancelling" ? "cancelling" : "running",
                  )}
                  …
                </Text>
              ) : null}
            </View>
          );
        })}

        {threadRead
          ? threadRead.pendingApprovals.map((approval) => (
              <ApprovalCardNative
                key={approval.approvalId}
                threadId={threadRead.thread.id}
                approval={approval}
                copy={copy}
                busy={
                  model.conversation.resolvingApprovalId === approval.approvalId
                }
                onRespond={model.conversation.respondApproval}
              />
            ))
          : null}
      </ScrollView>

      <ComposerNative model={model} copy={copy} mode="thread" />
    </View>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  content: { padding: spacing.md, gap: spacing.md },
  sectionGap: { gap: spacing.sm },
  smallGap: { gap: spacing.xs },
  userBubble: {
    alignSelf: "flex-end",
    maxWidth: "85%",
    borderWidth: 1,
    borderRadius: 14,
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
  },
  errorCard: {
    borderWidth: 1,
    borderRadius: 10,
    padding: spacing.sm,
  },
  traceTrigger: {
    flexDirection: "row",
    alignItems: "center",
    gap: 6,
    paddingVertical: 4,
  },
  tracePreviewMono: {
    flex: 1,
    fontFamily: "monospace",
  },
  tracePreviewProse: {
    flex: 1,
  },
  proseNote: {
    padding: spacing.sm,
    borderRadius: 8,
    borderWidth: 1,
    marginLeft: spacing.md,
  },
  groupList: {
    marginLeft: spacing.sm,
    paddingLeft: spacing.sm,
    borderLeftWidth: 1,
    gap: spacing.xs,
  },
  emptyState: {
    textAlign: "center",
    paddingVertical: spacing.lg,
  },
  code: {
    fontFamily: "monospace",
    fontSize: 12,
    padding: spacing.sm,
    borderRadius: 8,
    borderWidth: 1,
    marginLeft: spacing.md,
  },
});
