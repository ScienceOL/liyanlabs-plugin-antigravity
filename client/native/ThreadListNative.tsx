import { useState } from "react";
import {
  Button,
  Input,
  Pressable,
  ScrollView,
  SegmentedControl,
  Select,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type { AntigravityThreadSummary } from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  formatRelativeTime,
  runStateLabel,
  type AntigravityLabels,
} from "../shared/translations";
import { ComposerNative } from "./ComposerNative";
import { UsageSummaryNative } from "./UsageSummaryNative";

const allFilterValue = "__all__";

interface ThreadListNativeProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
  onOpenThread: (threadId: string) => void;
}

export function ThreadListNative({
  model,
  copy,
  onOpenThread,
}: ThreadListNativeProps) {
  const { colors } = useThemeColors();
  const [actionsThreadId, setActionsThreadId] = useState<string | null>(null);
  const [renamingId, setRenamingId] = useState<string | null>(null);
  const [renameDraft, setRenameDraft] = useState("");

  const beginRename = (thread: AntigravityThreadSummary) => {
    setActionsThreadId(null);
    setRenamingId(thread.id);
    setRenameDraft(thread.title);
  };

  const commitRename = async (threadId: string) => {
    const trimmed = renameDraft.trim();
    if (!trimmed) return;
    const ok = await model.manageThread(threadId, "rename", trimmed);
    if (ok) {
      setRenamingId(null);
      setRenameDraft("");
    }
  };

  const projects = model.threadsList.projects;
  const workspaces = model.threadsList.workspaces;
  const filterOptions = [
    { value: allFilterValue, label: copy.allWorkspaces },
    ...projects.map((proj) => ({
      value: `proj:${proj.id}`,
      label: proj.name,
    })),
    ...workspaces.map((ws) => ({
      value: `ws:${ws}`,
      label: folderBaseName(ws),
    })),
  ];
  const currentFilter = model.threadQuery.projectId
    ? `proj:${model.threadQuery.projectId}`
    : model.threadQuery.workspace
      ? `ws:${model.threadQuery.workspace}`
      : allFilterValue;

  return (
    <ScrollView
      style={styles.fill}
      contentContainerStyle={styles.content}
      keyboardShouldPersistTaps="handled"
    >
      <UsageSummaryNative model={model} copy={copy} />

      <ComposerNative model={model} copy={copy} mode="hub" />

      <View style={styles.toolbarGap}>
        <SegmentedControl
          segments={[
            { value: "active", label: copy.recentThreads },
            { value: "archived", label: copy.archivedThreads },
          ]}
          value={model.threadQuery.archived ? "archived" : "active"}
          onChange={(value) =>
            model.setThreadQuery((current) => ({
              ...current,
              archived: value === "archived",
            }))
          }
        />

        {filterOptions.length > 2 ? (
          <Select
            value={currentFilter}
            options={filterOptions}
            onChange={(value) => {
              if (value === allFilterValue) {
                model.setThreadQuery((current) => ({
                  ...current,
                  workspace: "",
                  projectId: "",
                }));
              } else if (value.startsWith("proj:")) {
                model.setThreadQuery((current) => ({
                  ...current,
                  projectId: value.slice(5),
                  workspace: "",
                }));
              } else if (value.startsWith("ws:")) {
                model.setThreadQuery((current) => ({
                  ...current,
                  workspace: value.slice(3),
                  projectId: "",
                }));
              }
            }}
          />
        ) : null}

        <Input
          value={model.threadQuery.search}
          onChangeText={(text) =>
            model.setThreadQuery((current) => ({ ...current, search: text }))
          }
          placeholder={copy.searchPlaceholder}
          accessibilityLabel={copy.searchPlaceholder}
          size="sm"
        />
      </View>

      {model.threadsList.error ? (
        <Text
          accessibilityRole="alert"
          style={[typography.caption, { color: colors.error }]}
        >
          {model.threadsList.error}
        </Text>
      ) : null}

      {model.threadsList.loading && model.threadsList.threads.length === 0 ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {copy.loadingThreads}
        </Text>
      ) : null}

      {!model.threadsList.loading && model.threadsList.threads.length === 0 ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {copy.noThreads}
        </Text>
      ) : null}

      <View style={[styles.rows, { borderTopColor: colors.separator }]}>
        {model.threadsList.threads.map((thread) => {
          const busy = model.managingThreadId === thread.id;
          const canMutate = model.daemonRunning && !busy;
          const expandedActions = actionsThreadId === thread.id;
          const relTime = formatRelativeTime(
            copy,
            thread.updatedAt ?? thread.createdAt,
          );
          const location =
            thread.projectName ||
            (thread.workspace ? folderBaseName(thread.workspace) : null);
          const metaText = [location, relTime].filter(Boolean).join(" · ");

          return (
            <View
              key={thread.id}
              style={[styles.row, { borderBottomColor: colors.separator }]}
            >
              {renamingId === thread.id ? (
                <View style={styles.renameBox}>
                  <Input
                    value={renameDraft}
                    onChangeText={setRenameDraft}
                    placeholder={copy.renamePlaceholder}
                    size="sm"
                  />
                  <View style={styles.actionRow}>
                    <Button
                      size="sm"
                      fullWidth={false}
                      disabled={!canMutate || !renameDraft.trim()}
                      onPress={() => void commitRename(thread.id)}
                    >
                      {copy.save}
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      fullWidth={false}
                      onPress={() => setRenamingId(null)}
                    >
                      {copy.cancel}
                    </Button>
                  </View>
                </View>
              ) : (
                <View style={styles.rowMain}>
                  <Pressable
                    accessibilityRole="button"
                    onPress={() => onOpenThread(thread.id)}
                    style={styles.rowBody}
                  >
                    <View style={styles.titleRow}>
                      {thread.runState !== "idle" ? (
                        <Text
                          style={[
                            typography.footnote,
                            {
                              color:
                                thread.runState === "waiting"
                                  ? colors.warning
                                  : colors.accent,
                            },
                          ]}
                        >
                          ● {runStateLabel(copy, thread.runState)}
                        </Text>
                      ) : null}
                      {thread.pinned ? (
                        <Text
                          style={[
                            typography.footnote,
                            { color: colors.textSecondary },
                          ]}
                        >
                          ★
                        </Text>
                      ) : null}
                      <Text
                        numberOfLines={1}
                        style={[
                          typography.bodyMedium,
                          styles.rowTitle,
                          { color: colors.text },
                        ]}
                      >
                        {thread.title || copy.untitledThread}
                      </Text>
                    </View>
                    {thread.preview ? (
                      <Text
                        numberOfLines={1}
                        style={[
                          typography.caption,
                          { color: colors.textSecondary },
                        ]}
                      >
                        {thread.preview}
                      </Text>
                    ) : null}
                    {metaText ? (
                      <Text
                        style={[
                          typography.footnote,
                          { color: colors.textTertiary },
                        ]}
                      >
                        {metaText}
                      </Text>
                    ) : null}
                  </Pressable>

                  <Pressable
                    accessibilityRole="button"
                    accessibilityLabel={copy.moreActions}
                    onPress={() =>
                      setActionsThreadId((current) =>
                        current === thread.id ? null : thread.id,
                      )
                    }
                    style={styles.moreBtn}
                  >
                    <Text
                      style={[typography.body, { color: colors.textTertiary }]}
                    >
                      ···
                    </Text>
                  </Pressable>
                </View>
              )}

              {expandedActions && renamingId !== thread.id ? (
                <View style={styles.actionRow}>
                  <Button
                    size="sm"
                    variant="ghost"
                    fullWidth={false}
                    disabled={!canMutate}
                    onPress={() => beginRename(thread)}
                  >
                    {copy.rename}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    fullWidth={false}
                    disabled={!canMutate}
                    onPress={() => {
                      setActionsThreadId(null);
                      void model.manageThread(
                        thread.id,
                        thread.pinned ? "unpin" : "pin",
                      );
                    }}
                  >
                    {thread.pinned ? copy.unpin : copy.pin}
                  </Button>
                  <Button
                    size="sm"
                    variant="ghost"
                    fullWidth={false}
                    disabled={!canMutate}
                    onPress={() => {
                      setActionsThreadId(null);
                      void model.manageThread(
                        thread.id,
                        thread.archived ? "unarchive" : "archive",
                      );
                    }}
                  >
                    {thread.archived ? copy.unarchive : copy.archive}
                  </Button>
                  <Button
                    size="sm"
                    variant="danger"
                    fullWidth={false}
                    disabled={!canMutate}
                    onPress={() => {
                      setActionsThreadId(null);
                      void model.deleteThread(thread.id);
                    }}
                  >
                    {copy.deleteAction}
                  </Button>
                </View>
              ) : null}
            </View>
          );
        })}
      </View>

      {model.threadsList.nextCursor ? (
        <Button
          size="sm"
          variant="ghost"
          loading={model.threadsList.loadingMore}
          onPress={() => void model.threadsList.loadMore()}
        >
          {copy.loadMore}
        </Button>
      ) : null}
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  fill: { flex: 1 },
  content: { padding: spacing.md, gap: spacing.md },
  toolbarGap: { gap: spacing.sm },
  rows: { borderTopWidth: StyleSheet.hairlineWidth },
  row: {
    borderBottomWidth: StyleSheet.hairlineWidth,
    paddingVertical: spacing.sm,
    gap: spacing.xs,
  },
  rowMain: {
    flexDirection: "row",
    alignItems: "flex-start",
    justifyContent: "space-between",
    gap: spacing.sm,
  },
  rowBody: { flex: 1, gap: 3 },
  titleRow: { flexDirection: "row", alignItems: "center", gap: 6 },
  rowTitle: { flex: 1 },
  moreBtn: { paddingHorizontal: 8, paddingVertical: 2 },
  renameBox: { gap: spacing.xs },
  actionRow: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
});
