import { useState } from "react";
import {
  Button,
  Input,
  Pressable,
  Select,
  StyleSheet,
  Text,
  TextInput,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  type AntigravityLabels,
} from "../shared/translations";

const defaultSentinel = "__default__";

interface ComposerNativeProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
  mode: "hub" | "thread";
}

export function ComposerNative({ model, copy, mode }: ComposerNativeProps) {
  const { colors } = useThemeColors();
  const [prompt, setPrompt] = useState("");
  const [cwdDraft, setCwdDraft] = useState("");
  const [selectedProjectId, setSelectedProjectId] = useState(defaultSentinel);
  const [selectedModel, setSelectedModel] = useState(defaultSentinel);
  const [optionsOpen, setOptionsOpen] = useState(false);

  const threadRead = model.conversation.threadRead;
  const isRunning =
    mode === "thread" &&
    (threadRead?.thread.runState === "running" ||
      threadRead?.thread.runState === "cancelling");
  const canDispatch = model.daemonRunning;

  const modelList = model.models.data?.models ?? [];
  const defaultModelId = model.models.data?.defaultModel ?? "";
  const defaultModelLabel =
    modelList.find((entry) => entry.id === defaultModelId)?.displayName ||
    defaultModelId ||
    copy.defaultOption;
  const modelOptions = [
    {
      value: defaultSentinel,
      label: defaultModelLabel,
    },
    ...modelList
      .filter((entry) => entry.id !== defaultModelId)
      .map((entry) => ({
        value: entry.id,
        label: entry.displayName,
      })),
  ];

  const projects =
    model.threadsList.projects.length > 0
      ? model.threadsList.projects
      : (model.overview.value?.overview.projects ?? []);
  const projectOptions = [
    { value: defaultSentinel, label: copy.defaultWorkspace },
    ...projects.map((proj) => ({ value: proj.id, label: proj.name })),
  ];

  const modelLabel =
    modelOptions.find((entry) => entry.value === selectedModel)?.label ??
    copy.defaultOption;
  const selectedProject = projects.find((proj) => proj.id === selectedProjectId);
  const summaryText = [
    mode === "hub"
      ? selectedProject?.name ||
        (cwdDraft.trim() ? folderBaseName(cwdDraft.trim()) : null)
      : null,
    modelLabel,
  ]
    .filter(Boolean)
    .join(" · ");

  const submitPrompt = async () => {
    const trimmed = prompt.trim();
    if (!trimmed || !canDispatch) return;
    setOptionsOpen(false);
    const chosenModel =
      selectedModel === defaultSentinel ? undefined : selectedModel;
    if (mode === "thread" && model.selectedThreadId && threadRead) {
      const ok = await model.conversation.sendTurn({
        threadId: threadRead.thread.id,
        prompt: trimmed,
        model: chosenModel,
      });
      if (ok) setPrompt("");
      return;
    }
    const ok = await model.conversation.startThread({
      prompt: trimmed,
      cwd: cwdDraft.trim() || undefined,
      projectId:
        selectedProjectId === defaultSentinel ? undefined : selectedProjectId,
      model: chosenModel,
    });
    if (ok) setPrompt("");
  };

  return (
    <View
      style={[
        mode === "hub" ? styles.hubCard : styles.threadComposer,
        {
          backgroundColor: colors.surfaceRaised,
          borderColor: colors.separatorStrong,
        },
      ]}
    >
      {model.conversation.error ? (
        <Text
          accessibilityRole="alert"
          style={[typography.caption, { color: colors.error }]}
        >
          {model.conversation.error}
        </Text>
      ) : null}

      <TextInput
        multiline
        value={prompt}
        onChangeText={setPrompt}
        editable={canDispatch}
        placeholder={
          !canDispatch
            ? copy.offlineComposerPlaceholder
            : mode === "hub"
              ? copy.hubPromptPlaceholder
              : copy.threadPromptPlaceholder
        }
        placeholderTextColor={colors.textPlaceholder}
        accessibilityLabel={copy.send}
        style={[styles.promptInput, { color: colors.text }]}
      />

      {optionsOpen ? (
        <View
          style={[styles.optionsDrawer, { borderTopColor: colors.separator }]}
        >
          {mode === "hub" ? (
            <>
              {projects.length > 0 ? (
                <Select
                  label={copy.projectsLabel}
                  value={selectedProjectId}
                  options={projectOptions}
                  onChange={(value) => {
                    setSelectedProjectId(value);
                    const proj = projects.find((entry) => entry.id === value);
                    if (proj?.workspacePath) setCwdDraft(proj.workspacePath);
                  }}
                />
              ) : null}
              <Input
                value={cwdDraft}
                onChangeText={(text) => {
                  setCwdDraft(text);
                  setSelectedProjectId(defaultSentinel);
                }}
                placeholder={copy.workspacePlaceholder}
                size="sm"
              />
            </>
          ) : null}
          <Select
            label={copy.modelLabel}
            value={selectedModel}
            options={modelOptions}
            onChange={setSelectedModel}
          />
        </View>
      ) : null}

      <View style={styles.footerRow}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={copy.composerOptions}
          onPress={() => setOptionsOpen((current) => !current)}
          style={styles.optionsTrigger}
        >
          <Text
            numberOfLines={1}
            style={[typography.footnote, { color: colors.textTertiary }]}
          >
            {summaryText} {optionsOpen ? "▴" : "▾"}
          </Text>
        </Pressable>

        <View style={styles.rowWrap}>
          {isRunning && threadRead ? (
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              disabled={!canDispatch}
              onPress={() =>
                void model.conversation.cancelTurn(threadRead.thread.id)
              }
            >
              {copy.stop}
            </Button>
          ) : null}
          <Button
            size="sm"
            variant="primary"
            fullWidth={false}
            loading={model.conversation.sending}
            disabled={!canDispatch || !prompt.trim()}
            onPress={() => void submitPrompt()}
          >
            {copy.send}
          </Button>
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  hubCard: {
    borderWidth: 1,
    borderRadius: 14,
    padding: spacing.md,
    gap: spacing.sm,
  },
  threadComposer: {
    borderTopWidth: 1,
    padding: spacing.md,
    gap: spacing.sm,
  },
  optionsDrawer: {
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingTop: spacing.sm,
    gap: spacing.sm,
  },
  promptInput: {
    minHeight: 44,
    maxHeight: 140,
    textAlignVertical: "top",
    fontSize: 14,
    lineHeight: 20,
  },
  footerRow: {
    flexDirection: "row",
    alignItems: "center",
    justifyContent: "space-between",
    gap: spacing.sm,
  },
  optionsTrigger: { flex: 1, paddingVertical: 4 },
  rowWrap: { flexDirection: "row", flexWrap: "wrap", gap: spacing.xs },
});
