import { useState } from "react";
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
} from "@liyanlabs/plugin-ui";
import type { AntigravityThreadItem } from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  runStateLabel,
  type AntigravityLabels,
} from "../shared/translations";
import { ApprovalCardNative } from "./ApprovalCardNative";
import { ComposerNative } from "./ComposerNative";

interface ConversationNativeProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
}

function singleLine(text: string | undefined): string {
  if (!text) return "";
  return text.replace(/\s+/g, " ").trim();
}

function formatStructured(value: unknown): string {
  if (typeof value === "string") return value;
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return String(value);
  }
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
    return (
      <Text selectable style={[typography.body, { color: colors.text }]}>
        {item.text ?? ""}
      </Text>
    );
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
  const previewText =
    item.kind === "command"
      ? singleLine(item.command ?? item.title)
      : item.kind === "code_edit" || item.kind === "file_view"
        ? item.filePath
          ? folderBaseName(item.filePath)
          : (item.title ?? "")
        : item.kind === "web_search"
          ? singleLine(item.query ?? item.title)
          : singleLine(item.title ?? item.summary ?? item.text);

  const statusText =
    item.kind === "command" && item.exitCode !== undefined
      ? item.exitCode === 0
        ? "✓ 0"
        : `✕ ${item.exitCode}`
      : item.kind === "code_edit" &&
          (item.additions !== undefined || item.deletions !== undefined)
        ? `+${item.additions ?? 0} -${item.deletions ?? 0}`
        : (item.status ?? "");

  const detailBody =
    item.kind === "command"
      ? [
          item.command ? `$ ${item.command}` : "",
          item.cwd ?? "",
          item.output ?? "",
        ]
          .filter(Boolean)
          .join("\n")
      : item.kind === "tool"
        ? [
            item.arguments !== undefined ? formatStructured(item.arguments) : "",
            item.result !== undefined ? formatStructured(item.result) : "",
            item.text ?? "",
            item.output ?? "",
          ]
            .filter(Boolean)
            .join("\n")
        : [
            item.filePath ?? "",
            item.diff ?? item.output ?? item.text ?? item.summary ?? "",
          ]
            .filter(Boolean)
            .join("\n");

  return (
    <View style={styles.smallGap}>
      <Pressable
        accessibilityRole="button"
        onPress={() => detailBody && setExpanded((current) => !current)}
        style={styles.traceTrigger}
      >
        <Text style={[typography.caption, { color: colors.textTertiary }]}>
          {expanded ? "▾" : "▸"}
        </Text>
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {kindLabel}
        </Text>
        {previewText ? (
          <Text
            numberOfLines={1}
            style={[
              typography.footnote,
              styles.tracePreview,
              { color: colors.textTertiary },
            ]}
          >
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
      </Pressable>

      {expanded && detailBody ? (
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
      ) : null}
    </View>
  );
}

export function ConversationNative({ model, copy }: ConversationNativeProps) {
  const { colors } = useThemeColors();
  const threadRead = model.conversation.threadRead;

  return (
    <View style={styles.fill}>
      <ScrollView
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
            {copy.loadEarlier}
          </Button>
        ) : null}

        {threadRead?.turns.map((turn) => (
          <View key={turn.id} style={styles.sectionGap}>
            {turn.items.map((item) => (
              <TurnItemNative key={item.id} item={item} copy={copy} />
            ))}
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
        ))}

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
  tracePreview: {
    flex: 1,
    fontFamily: "monospace",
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
