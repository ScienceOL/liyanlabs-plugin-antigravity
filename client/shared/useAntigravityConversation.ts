import { useCallback, useEffect, useRef, useState } from "react";
import {
  capabilityKey,
  decodeThreadRead,
  decodeTurnPoll,
  decodeTurnStart,
  type AntigravityThreadRead,
} from "./contract";
import {
  isConfirmationCancelled,
  type AntigravityClientContext,
} from "./hostTypes";
import { appendOptimisticTurn, applyPollEvents } from "./turnReducer";
import {
  invokeAntigravityAction,
  linkAbortSignal,
} from "./useAntigravityResources";

export const turnPollIntervalMs = 500;
const pageSize = 20;

export interface StartThreadInput {
  prompt: string;
  cwd?: string;
  projectId?: string;
  title?: string;
  model?: string;
}

export interface SendTurnInput {
  threadId: string;
  prompt: string;
  model?: string;
}

export interface RespondApprovalInput {
  threadId: string;
  approvalId: string;
  decision: string;
  commandLine?: string;
  answers?: Record<string, unknown>;
}

interface ConversationOptions {
  ctx: AntigravityClientContext;
  available: boolean;
  homeId: string;
  selectedThreadId: string | null;
  visible: boolean;
  refreshTick: number;
  onThreadStarted: (threadId: string) => void;
  onTurnFinished: () => void;
}

export function useAntigravityConversation({
  ctx,
  available,
  homeId,
  selectedThreadId,
  visible,
  refreshTick,
  onThreadStarted,
  onTurnFinished,
}: ConversationOptions) {
  const [threadRead, setThreadRead] = useState<AntigravityThreadRead | null>(
    null,
  );
  const [loading, setLoading] = useState(false);
  const [loadingEarlier, setLoadingEarlier] = useState(false);
  const [sending, setSending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [resolvingApprovalId, setResolvingApprovalId] = useState<string | null>(
    null,
  );

  const cursorRef = useRef<number>(0);
  const skipNextReadForIdRef = useRef<string | null>(null);
  const actionControllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    const controller = new AbortController();
    actionControllerRef.current = controller;
    const unlink = linkAbortSignal(ctx.signal, controller);
    return () => {
      controller.abort();
      if (actionControllerRef.current === controller) {
        actionControllerRef.current = null;
      }
      unlink();
    };
  }, [ctx, homeId]);

  useEffect(() => {
    if (!available || !selectedThreadId) {
      setThreadRead(null);
      setLoading(false);
      setError(null);
      cursorRef.current = 0;
      return;
    }
    if (skipNextReadForIdRef.current === selectedThreadId) {
      skipNextReadForIdRef.current = null;
      return;
    }
    const controller = new AbortController();
    const unlink = linkAbortSignal(ctx.signal, controller);
    setLoading(true);
    setError(null);
    const args: Record<string, unknown> = {
      threadId: selectedThreadId,
      limit: pageSize,
    };
    if (homeId) args.homeId = homeId;
    ctx.tools
      .call(
        {
          capabilityKey,
          toolName: "antigravity.thread.read",
          arguments: args,
        },
        { signal: controller.signal },
      )
      .then((reply) => {
        if (controller.signal.aborted) return;
        const decoded = decodeThreadRead(reply);
        setThreadRead(decoded);
        cursorRef.current = decoded.cursor;
        setLoading(false);
      })
      .catch((caught) => {
        if (controller.signal.aborted) return;
        setError(caught instanceof Error ? caught.message : String(caught));
        setLoading(false);
      });
    return () => {
      controller.abort();
      unlink();
    };
  }, [ctx, available, homeId, selectedThreadId, refreshTick]);

  const shouldPoll = Boolean(
    visible &&
      available &&
      selectedThreadId &&
      threadRead?.daemonRunning &&
      threadRead.thread.id === selectedThreadId &&
      (threadRead.thread.runState === "running" ||
        threadRead.thread.runState === "waiting" ||
        threadRead.thread.runState === "cancelling" ||
        threadRead.pendingApprovals.length > 0),
  );

  useEffect(() => {
    if (!shouldPoll || !selectedThreadId) return;
    const controller = new AbortController();
    const unlink = linkAbortSignal(ctx.signal, controller);
    let timerId: ReturnType<typeof setTimeout> | null = null;

    const pollOnce = async () => {
      if (controller.signal.aborted) return;
      const args: Record<string, unknown> = {
        threadId: selectedThreadId,
        afterCursor: cursorRef.current,
      };
      if (homeId) args.homeId = homeId;
      try {
        const reply = await ctx.tools.call(
          {
            capabilityKey,
            toolName: "antigravity.turn.poll",
            arguments: args,
          },
          { signal: controller.signal },
        );
        if (controller.signal.aborted) return;
        const poll = decodeTurnPoll(reply);
        cursorRef.current = Math.max(cursorRef.current, poll.cursor);
        let finished = false;
        let needsRefresh = false;
        setThreadRead((current) => {
          const applied = applyPollEvents(current, poll);
          finished = applied.turnFinished;
          needsRefresh = applied.needsRefresh;
          return applied.thread;
        });
        if (finished || needsRefresh) {
          onTurnFinished();
        }
        if (
          poll.runState === "running" ||
          poll.runState === "waiting" ||
          poll.runState === "cancelling" ||
          poll.pendingApprovals.length > 0
        ) {
          timerId = setTimeout(() => void pollOnce(), turnPollIntervalMs);
        }
      } catch (caught) {
        if (controller.signal.aborted) return;
        setError(caught instanceof Error ? caught.message : String(caught));
      }
    };

    timerId = setTimeout(() => void pollOnce(), turnPollIntervalMs);
    return () => {
      controller.abort();
      if (timerId !== null) clearTimeout(timerId);
      unlink();
    };
  }, [shouldPoll, selectedThreadId, ctx, homeId, onTurnFinished]);

  const loadEarlierTurns = useCallback(async () => {
    if (!available || !threadRead || !threadRead.hasMore || loadingEarlier) {
      return;
    }
    const controller = actionControllerRef.current;
    if (!controller || controller.signal.aborted) return;
    setLoadingEarlier(true);
    const currentStart = threadRead.turnOffset;
    const offset = Math.max(0, currentStart - pageSize);
    const limit = Math.max(1, currentStart - offset);
    const args: Record<string, unknown> = {
      threadId: threadRead.thread.id,
      turnOffset: offset,
      limit,
    };
    if (homeId) args.homeId = homeId;
    try {
      const reply = await ctx.tools.call(
        {
          capabilityKey,
          toolName: "antigravity.thread.read",
          arguments: args,
        },
        { signal: controller.signal },
      );
      if (controller.signal.aborted) return;
      const older = decodeThreadRead(reply);
      setThreadRead((current) => {
        if (!current || current.thread.id !== older.thread.id) return current;
        const seen = new Set(current.turns.map((turn) => turn.id));
        const prepended = older.turns.filter((turn) => !seen.has(turn.id));
        const mergedTurns = [...prepended, ...current.turns];
        const nextOffset =
          prepended.length > 0
            ? Math.min(currentStart, older.turnOffset, prepended[0].index)
            : Math.min(currentStart, offset);
        const nextHasMore =
          prepended.length > 0
            ? nextOffset > 0
            : older.hasMore && nextOffset > 0;
        return {
          ...current,
          turns: mergedTurns,
          totalTurns: Math.max(current.totalTurns, older.totalTurns, mergedTurns.length),
          turnOffset: nextOffset,
          hasMore: nextHasMore,
        };
      });
    } catch (caught) {
      if (!controller.signal.aborted) {
        setError(caught instanceof Error ? caught.message : String(caught));
      }
    } finally {
      setLoadingEarlier(false);
    }
  }, [available, ctx, homeId, loadingEarlier, threadRead]);

  const startThread = useCallback(
    async (input: StartThreadInput): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller || sending) return false;
      const prompt = input.prompt.trim();
      if (!prompt) return false;
      setSending(true);
      setError(null);
      const args: Record<string, unknown> = { prompt };
      if (homeId) args.homeId = homeId;
      if (input.cwd?.trim()) args.cwd = input.cwd.trim();
      if (input.projectId) args.projectId = input.projectId;
      if (input.title?.trim()) args.title = input.title.trim();
      if (input.model) args.model = input.model;
      try {
        const reply = await invokeAntigravityAction(
          ctx,
          {
            capabilityKey,
            toolName: "antigravity.thread.start",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        const started = decodeTurnStart(reply);
        cursorRef.current = started.cursor;
        skipNextReadForIdRef.current = started.threadId;
        setThreadRead(
          appendOptimisticTurn(null, {
            homeId: started.homeId,
            threadId: started.threadId,
            prompt,
            title: started.title,
            projectId: started.projectId,
            workspace: started.workspace ?? input.cwd?.trim(),
            model: started.model ?? input.model,
            cursor: started.cursor,
          }),
        );
        onThreadStarted(started.threadId);
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setSending(false);
      }
    },
    [available, ctx, homeId, onThreadStarted, sending],
  );

  const sendTurn = useCallback(
    async (input: SendTurnInput): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller || sending) return false;
      const prompt = input.prompt.trim();
      if (!prompt) return false;
      setSending(true);
      setError(null);
      const args: Record<string, unknown> = {
        threadId: input.threadId,
        prompt,
      };
      if (homeId) args.homeId = homeId;
      if (input.model) args.model = input.model;
      try {
        const reply = await invokeAntigravityAction(
          ctx,
          {
            capabilityKey,
            toolName: "antigravity.turn.send",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        const started = decodeTurnStart(reply);
        cursorRef.current = Math.max(cursorRef.current, started.cursor);
        setThreadRead((current) =>
          appendOptimisticTurn(current, {
            homeId: started.homeId,
            threadId: started.threadId,
            prompt,
            model: input.model,
            cursor: started.cursor,
          }),
        );
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setSending(false);
      }
    },
    [available, ctx, homeId, sending],
  );

  const cancelTurn = useCallback(
    async (threadId: string, killBackgroundTasks = false): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setError(null);
      const args: Record<string, unknown> = { threadId };
      if (homeId) args.homeId = homeId;
      if (killBackgroundTasks) args.killBackgroundTasks = true;
      try {
        await invokeAntigravityAction(
          ctx,
          {
            capabilityKey,
            toolName: "antigravity.turn.cancel",
            arguments: args,
          },
          controller.signal,
        );
        setThreadRead((current) =>
          current && current.thread.id === threadId
            ? {
                ...current,
                thread: { ...current.thread, runState: "cancelling" },
              }
            : current,
        );
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      }
    },
    [available, ctx, homeId],
  );

  const respondApproval = useCallback(
    async (input: RespondApprovalInput): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setResolvingApprovalId(input.approvalId);
      setError(null);
      const args: Record<string, unknown> = {
        threadId: input.threadId,
        approvalId: input.approvalId,
        decision: input.decision,
      };
      if (homeId) args.homeId = homeId;
      if (input.commandLine) args.commandLine = input.commandLine;
      if (input.answers) args.answers = input.answers;
      try {
        await invokeAntigravityAction(
          ctx,
          {
            capabilityKey,
            toolName: "antigravity.approval.respond",
            arguments: args,
          },
          controller.signal,
        );
        if (!controller.signal.aborted) {
          setThreadRead((current) => {
            if (!current || current.thread.id !== input.threadId) return current;
            const remaining = current.pendingApprovals.filter(
              (entry) => entry.approvalId !== input.approvalId,
            );
            return {
              ...current,
              thread: {
                ...current.thread,
                runState: remaining.length > 0 ? "waiting" : "running",
              },
              pendingApprovals: remaining,
            };
          });
        }
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setError(caught instanceof Error ? caught.message : String(caught));
        }
        return false;
      } finally {
        setResolvingApprovalId(null);
      }
    },
    [available, ctx, homeId],
  );

  return {
    threadRead,
    loading,
    loadingEarlier,
    sending,
    error,
    resolvingApprovalId,
    loadEarlierTurns,
    startThread,
    sendTurn,
    cancelTurn,
    respondApproval,
  };
}
