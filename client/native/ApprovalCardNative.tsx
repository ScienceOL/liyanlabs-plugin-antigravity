import { useState } from "react";
import {
  Button,
  Input,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type {
  AntigravityApprovalQuestion,
  AntigravityPendingApproval,
} from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import type { AntigravityLabels } from "../shared/translations";

interface ApprovalCardNativeProps {
  threadId: string;
  approval: AntigravityPendingApproval;
  copy: AntigravityLabels;
  busy: boolean;
  onRespond: AntigravityWorkspaceModel["conversation"]["respondApproval"];
}

interface QuestionDraft {
  selectedOptionIds: string[];
  writeInResponse: string;
}

export function ApprovalCardNative({
  threadId,
  approval,
  copy,
  busy,
  onRespond,
}: ApprovalCardNativeProps) {
  const { colors } = useThemeColors();
  const [commandDraft, setCommandDraft] = useState(approval.command ?? "");
  const [questionDrafts, setQuestionDrafts] = useState<
    Record<string, QuestionDraft>
  >({});

  const toggleOption = (
    question: AntigravityApprovalQuestion,
    optionId: string,
  ) => {
    setQuestionDrafts((current) => {
      const prev = current[question.id] ?? {
        selectedOptionIds: [],
        writeInResponse: "",
      };
      const nextIds = question.isMultiSelect
        ? prev.selectedOptionIds.includes(optionId)
          ? prev.selectedOptionIds.filter((id) => id !== optionId)
          : [...prev.selectedOptionIds, optionId]
        : prev.selectedOptionIds[0] === optionId
          ? []
          : [optionId];
      return {
        ...current,
        [question.id]: { ...prev, selectedOptionIds: nextIds },
      };
    });
  };

  const updateWriteIn = (questionId: string, text: string) => {
    setQuestionDrafts((current) => {
      const prev = current[questionId] ?? {
        selectedOptionIds: [],
        writeInResponse: "",
      };
      return {
        ...current,
        [questionId]: { ...prev, writeInResponse: text },
      };
    });
  };

  const buildAnswers = (): Record<string, unknown> => {
    const payload: Record<string, unknown> = {};
    for (const question of approval.questions ?? []) {
      const draft = questionDrafts[question.id];
      if (!draft) continue;
      const writeIn = draft.writeInResponse.trim();
      if (draft.selectedOptionIds.length === 0 && !writeIn) continue;
      payload[question.id] = {
        selectedOptionIds: draft.selectedOptionIds,
        writeInResponse: writeIn,
      };
    }
    return payload;
  };

  const respond = (decision: string) => {
    const editedCommand =
      approval.kind === "run_command" &&
      commandDraft.trim() &&
      commandDraft.trim() !== (approval.command ?? "").trim()
        ? commandDraft.trim()
        : undefined;
    void onRespond({
      threadId,
      approvalId: approval.approvalId,
      decision,
      commandLine: editedCommand,
      answers:
        approval.kind === "ask_question" && decision === "submit"
          ? buildAnswers()
          : undefined,
    });
  };

  const allowsScope =
    approval.kind === "permission" || approval.kind === "file_permission";
  const allowed = new Set(approval.allowedDecisions);

  return (
    <View
      style={[
        styles.card,
        { backgroundColor: colors.surfaceRaised, borderColor: colors.warning },
      ]}
    >
      <Text style={[typography.bodySemibold, { color: colors.text }]}>
        {approval.title || copy.approvalRequired}
      </Text>
      {approval.summary ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {approval.summary}
        </Text>
      ) : null}
      {approval.command ? (
        <Text
          selectable
          style={[
            styles.code,
            { backgroundColor: colors.surface, color: colors.text },
          ]}
        >
          $ {approval.command}
        </Text>
      ) : null}
      {approval.filePath ? (
        <Text
          selectable
          style={[typography.footnote, { color: colors.textSecondary }]}
        >
          {approval.filePath}
        </Text>
      ) : null}
      {approval.diff ? (
        <Text
          selectable
          style={[
            styles.code,
            { backgroundColor: colors.surface, color: colors.text },
          ]}
        >
          {approval.diff}
        </Text>
      ) : null}

      {!approval.supported ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {approval.unsupportedReason || copy.openInAntigravityHint}
        </Text>
      ) : approval.kind === "ask_question" &&
        approval.questions &&
        approval.questions.length > 0 ? (
        <View style={styles.sectionGap}>
          {approval.questions.map((question) => {
            const draft = questionDrafts[question.id] ?? {
              selectedOptionIds: [],
              writeInResponse: "",
            };
            return (
              <View key={question.id} style={styles.smallGap}>
                <Text
                  style={[typography.captionMedium, { color: colors.text }]}
                >
                  {question.question}
                </Text>
                {question.options && question.options.length > 0 ? (
                  <View style={styles.rowWrap}>
                    {question.options.map((option) => (
                      <Button
                        key={option.id}
                        size="sm"
                        fullWidth={false}
                        variant={
                          draft.selectedOptionIds.includes(option.id)
                            ? "primary"
                            : "secondary"
                        }
                        onPress={() => toggleOption(question, option.id)}
                      >
                        {option.label}
                      </Button>
                    ))}
                  </View>
                ) : null}
                <Input
                  value={draft.writeInResponse}
                  onChangeText={(text) => updateWriteIn(question.id, text)}
                  placeholder={copy.answerPlaceholder}
                  size="sm"
                />
              </View>
            );
          })}
          <View style={styles.rowWrap}>
            <Button
              size="sm"
              fullWidth={false}
              loading={busy}
              onPress={() => respond("submit")}
            >
              {copy.submitAnswers}
            </Button>
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              disabled={busy}
              onPress={() => respond("cancel")}
            >
              {copy.cancel}
            </Button>
          </View>
        </View>
      ) : (
        <View style={styles.sectionGap}>
          {approval.kind === "run_command" ? (
            <Input
              value={commandDraft}
              onChangeText={setCommandDraft}
              placeholder={copy.commandOverridePlaceholder}
              size="sm"
            />
          ) : null}
          <View style={styles.rowWrap}>
            <Button
              size="sm"
              fullWidth={false}
              loading={busy}
              onPress={() => respond("allow")}
            >
              {copy.allowOnce}
            </Button>
            {allowsScope &&
            (allowed.size === 0 || allowed.has("allow_conversation")) ? (
              <Button
                size="sm"
                variant="secondary"
                fullWidth={false}
                disabled={busy}
                onPress={() => respond("allow_conversation")}
              >
                {copy.allowConversation}
              </Button>
            ) : null}
            {allowsScope &&
            (allowed.size === 0 || allowed.has("allow_workspace")) ? (
              <Button
                size="sm"
                variant="secondary"
                fullWidth={false}
                disabled={busy}
                onPress={() => respond("allow_workspace")}
              >
                {copy.allowWorkspace}
              </Button>
            ) : null}
            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              disabled={busy}
              onPress={() => respond("decline")}
            >
              {copy.decline}
            </Button>
          </View>
        </View>
      )}
    </View>
  );
}

const styles = StyleSheet.create({
  sectionGap: { gap: spacing.sm },
  smallGap: { gap: spacing.xs },
  card: {
    borderWidth: 1,
    borderRadius: 10,
    padding: spacing.md,
    gap: spacing.xs,
  },
  code: {
    fontFamily: "monospace",
    fontSize: 12,
    padding: spacing.sm,
    borderRadius: 6,
  },
  rowWrap: { flexDirection: "row", flexWrap: "wrap", gap: spacing.sm },
});
