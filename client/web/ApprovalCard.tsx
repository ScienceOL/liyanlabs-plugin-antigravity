import { useState } from "react";
import { Button, Input, Loader } from "@liyanlabs/plugin-ui";
import type {
  AntigravityApprovalQuestion,
  AntigravityPendingApproval,
} from "../shared/contract";
import type { RespondApprovalInput } from "../shared/hooks";
import type { AntigravityLabels } from "../shared/translations";

interface ApprovalCardProps {
  threadId: string;
  approval: AntigravityPendingApproval;
  copy: AntigravityLabels;
  busy: boolean;
  onRespond: (input: RespondApprovalInput) => Promise<boolean>;
}

interface QuestionAnswerDraft {
  selectedOptionIds: string[];
  writeInResponse: string;
}

function approvalKindLabel(
  copy: AntigravityLabels,
  kind: AntigravityPendingApproval["kind"],
): string {
  switch (kind) {
    case "run_command":
      return copy.approvalCommand;
    case "permission":
      return copy.approvalPermission;
    case "file_permission":
      return copy.approvalFilePermission;
    case "mcp":
      return copy.approvalMcp;
    case "ask_question":
      return copy.approvalQuestion;
    case "browser_setup":
      return copy.approvalBrowserSetup;
    default:
      return copy.approvalGeneric;
  }
}

export function ApprovalCard({
  threadId,
  approval,
  copy,
  busy,
  onRespond,
}: ApprovalCardProps) {
  const [commandDraft, setCommandDraft] = useState(approval.command ?? "");
  const [questionDrafts, setQuestionDrafts] = useState<
    Record<string, QuestionAnswerDraft>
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
      let nextIds: string[];
      if (question.isMultiSelect) {
        nextIds = prev.selectedOptionIds.includes(optionId)
          ? prev.selectedOptionIds.filter((id) => id !== optionId)
          : [...prev.selectedOptionIds, optionId];
      } else {
        nextIds =
          prev.selectedOptionIds[0] === optionId ? [] : [optionId];
      }
      return {
        ...current,
        [question.id]: { ...prev, selectedOptionIds: nextIds },
      };
    });
  };

  const updateWriteIn = (questionId: string, value: string) => {
    setQuestionDrafts((current) => {
      const prev = current[questionId] ?? {
        selectedOptionIds: [],
        writeInResponse: "",
      };
      return {
        ...current,
        [questionId]: { ...prev, writeInResponse: value },
      };
    });
  };

  const buildAnswersPayload = (): Record<string, unknown> => {
    const payload: Record<string, unknown> = {};
    for (const question of approval.questions ?? []) {
      const draft = questionDrafts[question.id];
      if (!draft) continue;
      const trimmedWriteIn = draft.writeInResponse.trim();
      if (draft.selectedOptionIds.length === 0 && !trimmedWriteIn) continue;
      payload[question.id] = {
        selectedOptionIds: draft.selectedOptionIds,
        writeInResponse: trimmedWriteIn,
      };
    }
    return payload;
  };

  const submitDecision = (decision: string) => {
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
          ? buildAnswersPayload()
          : undefined,
    });
  };

  const allowsScope =
    approval.kind === "permission" || approval.kind === "file_permission";
  const allowed = new Set(approval.allowedDecisions);

  return (
    <section
      className="ag-plugin-approval"
      aria-label={copy.approvalRequired}
      data-testid={`approval-card-${approval.approvalId}`}
    >
      <div className="ag-plugin-approval-head">
        <span className="ag-plugin-approval-title">
          <span className="ag-plugin-dot" data-tone="warn" />
          <span>{approval.title || approvalKindLabel(copy, approval.kind)}</span>
        </span>
        <span className="ag-plugin-approval-tag">
          {approvalKindLabel(copy, approval.kind)}
        </span>
      </div>

      {approval.summary ? (
        <p className="ag-plugin-muted" style={{ fontSize: 12.5 }}>
          {approval.summary}
        </p>
      ) : null}

      {approval.command ? (
        <pre className="ag-plugin-codeblock ag-plugin-mono">
          $ {approval.command}
        </pre>
      ) : null}

      {approval.cwd ? (
        <span
          className="ag-plugin-muted ag-plugin-mono"
          style={{ fontSize: 11.5 }}
        >
          {approval.cwd}
        </span>
      ) : null}

      {approval.filePath ? (
        <div className="ag-plugin-thread-meta">
          <span className="ag-plugin-chip ag-plugin-mono">
            {approval.filePath}
          </span>
        </div>
      ) : null}

      {approval.diff ? (
        <pre className="ag-plugin-diff ag-plugin-mono">{approval.diff}</pre>
      ) : null}

      {!approval.supported ? (
        <p className="ag-plugin-muted" style={{ fontSize: 12.5 }} role="status">
          {approval.unsupportedReason || copy.openInAntigravityHint}
        </p>
      ) : approval.kind === "ask_question" &&
        approval.questions &&
        approval.questions.length > 0 ? (
        <div className="ag-plugin-turn">
          {approval.questions.map((question) => {
            const draft = questionDrafts[question.id] ?? {
              selectedOptionIds: [],
              writeInResponse: "",
            };
            return (
              <div key={question.id} className="ag-plugin-question">
                {question.header ? (
                  <span className="ag-plugin-chip">{question.header}</span>
                ) : null}
                <span>{question.question}</span>
                {question.options && question.options.length > 0 ? (
                  <div className="ag-plugin-option-row">
                    {question.options.map((option) => (
                      <Button
                        key={option.id}
                        type="button"
                        size="xs"
                        variant={
                          draft.selectedOptionIds.includes(option.id)
                            ? "default"
                            : "outline"
                        }
                        title={option.description}
                        onClick={() => toggleOption(question, option.id)}
                      >
                        {option.label}
                      </Button>
                    ))}
                  </div>
                ) : null}
                <Input
                  value={draft.writeInResponse}
                  onChange={(event) =>
                    updateWriteIn(question.id, event.target.value)
                  }
                  placeholder={copy.answerPlaceholder}
                  aria-label={question.question}
                />
              </div>
            );
          })}
          <div className="ag-plugin-approval-actions">
            <Button
              type="button"
              size="sm"
              disabled={busy}
              onClick={() => submitDecision("submit")}
            >
              {busy ? <Loader size={14} aria-hidden /> : null}
              {copy.submitAnswers}
            </Button>
            <Button
              type="button"
              size="sm"
              variant="ghost"
              disabled={busy}
              onClick={() => submitDecision("cancel")}
            >
              {copy.cancel}
            </Button>
          </div>
        </div>
      ) : (
        <>
          {approval.kind === "run_command" ? (
            <Input
              value={commandDraft}
              onChange={(event) => setCommandDraft(event.target.value)}
              placeholder={copy.commandOverridePlaceholder}
              aria-label={copy.commandOverridePlaceholder}
            />
          ) : null}
          <div className="ag-plugin-approval-actions">
            <Button
              type="button"
              size="sm"
              disabled={busy}
              onClick={() => submitDecision("allow")}
            >
              {busy ? <Loader size={14} aria-hidden /> : null}
              {copy.allowOnce}
            </Button>
            {allowsScope &&
            (allowed.size === 0 || allowed.has("allow_conversation")) ? (
              <Button
                type="button"
                size="sm"
                variant="secondary"
                disabled={busy}
                onClick={() => submitDecision("allow_conversation")}
              >
                {copy.allowConversation}
              </Button>
            ) : null}
            {allowsScope &&
            (allowed.size === 0 || allowed.has("allow_workspace")) ? (
              <Button
                type="button"
                size="sm"
                variant="secondary"
                disabled={busy}
                onClick={() => submitDecision("allow_workspace")}
              >
                {copy.allowWorkspace}
              </Button>
            ) : null}
            <Button
              type="button"
              size="sm"
              variant="ghost"
              disabled={busy}
              onClick={() => submitDecision("decline")}
            >
              {copy.decline}
            </Button>
          </div>
        </>
      )}
    </section>
  );
}
