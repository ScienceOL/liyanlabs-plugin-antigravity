import { useCallback, useEffect, useLayoutEffect, useRef } from "react";
import { Loader } from "@liyanlabs/plugin-ui";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import { groupTurnItems } from "../shared/traceGroup";
import { runStateLabel, type AntigravityLabels } from "../shared/translations";
import { ApprovalCard } from "./ApprovalCard";
import { ComposerBar } from "./ComposerBar";
import { TraceGroupView, TurnItemView } from "./TurnItemView";

interface ConversationPaneProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
}

export function ConversationPane({ model, copy }: ConversationPaneProps) {
  const threadRead = model.conversation.threadRead;
  const isOfflineTranscript = threadRead?.source === "transcript";
  const timelineRef = useRef<HTMLDivElement | null>(null);
  const stickToBottomRef = useRef(true);
  const lastScrolledThreadRef = useRef<string | null>(null);
  const prependAnchorRef = useRef<{
    scrollHeight: number;
    scrollTop: number;
  } | null>(null);

  const threadId = threadRead?.thread.id ?? null;
  const turns = threadRead?.turns ?? [];
  const firstTurnId = turns[0]?.id ?? "";
  const lastTurn = turns[turns.length - 1];
  const tailSignature = `${turns.length}:${lastTurn?.id ?? ""}:${lastTurn?.items.length ?? 0}:${lastTurn?.status ?? ""}:${threadRead?.pendingApprovals.length ?? 0}`;

  const handleTimelineScroll = useCallback(() => {
    const el = timelineRef.current;
    if (!el) return;
    const distanceFromBottom = el.scrollHeight - el.scrollTop - el.clientHeight;
    stickToBottomRef.current = distanceFromBottom <= 80;
  }, []);

  useEffect(() => {
    if (!threadId || turns.length === 0) return;
    if (lastScrolledThreadRef.current === threadId) return;
    lastScrolledThreadRef.current = threadId;
    stickToBottomRef.current = true;
    const el = timelineRef.current;
    if (el) {
      el.scrollTop = el.scrollHeight;
    }
  }, [threadId, turns.length]);

  useLayoutEffect(() => {
    const anchor = prependAnchorRef.current;
    const el = timelineRef.current;
    if (anchor && el) {
      const delta = el.scrollHeight - anchor.scrollHeight;
      if (delta > 0) {
        el.scrollTop = anchor.scrollTop + delta;
      }
      prependAnchorRef.current = null;
    }
  }, [firstTurnId, turns.length]);

  useEffect(() => {
    if (!threadId || !stickToBottomRef.current || prependAnchorRef.current) {
      return;
    }
    const el = timelineRef.current;
    if (el) {
      el.scrollTop = el.scrollHeight;
    }
  }, [threadId, tailSignature]);

  const handleLoadEarlier = useCallback(() => {
    const el = timelineRef.current;
    if (el) {
      prependAnchorRef.current = {
        scrollHeight: el.scrollHeight,
        scrollTop: el.scrollTop,
      };
    }
    void model.conversation.loadEarlierTurns();
  }, [model.conversation]);

  const remainingEarlier =
    threadRead && threadRead.hasMore
      ? Math.max(0, threadRead.turnOffset)
      : 0;

  return (
    <main className="ag-plugin-thread-view" aria-label={copy.tabsChat}>
      {isOfflineTranscript ? (
        <div className="ag-plugin-banner" data-tone="warn" role="status">
          <span>{copy.offlineHistoryNotice}</span>
        </div>
      ) : null}

      <div
        ref={timelineRef}
        className="ag-plugin-timeline"
        onScroll={handleTimelineScroll}
      >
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
              onClick={handleLoadEarlier}
            >
              {model.conversation.loadingEarlier ? (
                <Loader size={13} aria-hidden />
              ) : null}
              <span>
                {remainingEarlier > 0
                  ? `${copy.loadEarlier} (${remainingEarlier} ${copy.earlierTurnsSuffix})`
                  : copy.loadEarlier}
              </span>
            </button>
          ) : null}

          {threadRead &&
          !model.conversation.loading &&
          turns.length === 0 &&
          threadRead.pendingApprovals.length === 0 ? (
            <div className="ag-plugin-empty-state">
              {copy.emptyThreadHistory}
            </div>
          ) : null}

          {turns.map((turn) => {
            const segments = groupTurnItems(turn.items);
            return (
              <div key={turn.id} className="ag-plugin-turn">
                {segments.map((segment) =>
                  segment.kind === "trace_group" ? (
                    <TraceGroupView
                      key={segment.id}
                      items={segment.items}
                      copy={copy}
                    />
                  ) : (
                    <TurnItemView
                      key={segment.item.id}
                      item={segment.item}
                      copy={copy}
                    />
                  ),
                )}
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
            );
          })}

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
