import { Loader } from "@liyanlabs/plugin-ui";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import { runStateLabel, type AntigravityLabels } from "../shared/translations";
import { ApprovalCard } from "./ApprovalCard";
import { ComposerBar } from "./ComposerBar";
import { TurnItemView } from "./TurnItemView";

interface ConversationPaneProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
}

export function ConversationPane({ model, copy }: ConversationPaneProps) {
  const threadRead = model.conversation.threadRead;
  const isOfflineTranscript = threadRead?.source === "transcript";

  return (
    <main className="ag-plugin-thread-view" aria-label={copy.tabsChat}>
      {isOfflineTranscript ? (
        <div className="ag-plugin-banner" data-tone="warn" role="status">
          <span>{copy.offlineHistoryNotice}</span>
        </div>
      ) : null}

      <div className="ag-plugin-timeline">
        <div className="ag-plugin-reading-col">
          {model.conversation.loading && !threadRead ? (
            <div className="ag-plugin-thread-meta">
              <Loader size={15} aria-hidden />
              <span>{copy.loadingThread}</span>
            </div>
          ) : null}

          {threadRead?.hasMore ? (
            <button
              type="button"
              className="ag-plugin-load-more"
              disabled={model.conversation.loadingEarlier}
              onClick={() => void model.conversation.loadEarlierTurns()}
            >
              {model.conversation.loadingEarlier ? (
                <Loader size={13} aria-hidden />
              ) : null}
              <span>{copy.loadEarlier}</span>
            </button>
          ) : null}

          {threadRead?.turns.map((turn) => (
            <div key={turn.id} className="ag-plugin-turn">
              {turn.items.map((item) => (
                <TurnItemView key={item.id} item={item} copy={copy} />
              ))}
              {turn.status === "running" || turn.status === "cancelling" ? (
                <div className="ag-plugin-turn-meta">
                  <Loader size={12} aria-hidden />
                  <span>
                    {runStateLabel(
                      copy,
                      turn.status === "cancelling" ? "cancelling" : "running",
                    )}
                  </span>
                </div>
              ) : null}
            </div>
          ))}

          {threadRead
            ? threadRead.pendingApprovals.map((approval) => (
                <ApprovalCard
                  key={approval.approvalId}
                  threadId={threadRead.thread.id}
                  approval={approval}
                  copy={copy}
                  busy={
                    model.conversation.resolvingApprovalId ===
                    approval.approvalId
                  }
                  onRespond={model.conversation.respondApproval}
                />
              ))
            : null}
        </div>
      </div>

      <div className="ag-plugin-thread-composer-wrap">
        <div className="ag-plugin-thread-composer-inner">
          <ComposerBar model={model} copy={copy} mode="thread" />
        </div>
      </div>
    </main>
  );
}
