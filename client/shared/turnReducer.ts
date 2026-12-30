import type {
  AntigravityThreadItem,
  AntigravityThreadRead,
  AntigravityThreadTurn,
  AntigravityTurnPoll,
} from "./contractTypes";

export interface PollApplyResult {
  thread: AntigravityThreadRead | null;
  turnFinished: boolean;
  needsRefresh: boolean;
}

function upsertItem(
  items: readonly AntigravityThreadItem[],
  nextItem: AntigravityThreadItem,
): AntigravityThreadItem[] {
  const idx = items.findIndex((entry) => entry.id === nextItem.id);
  if (idx === -1) {
    return [...items, nextItem];
  }
  const updated = items.slice();
  updated[idx] = { ...updated[idx]!, ...nextItem };
  return updated;
}

export function applyPollEvents(
  current: AntigravityThreadRead | null,
  poll: AntigravityTurnPoll,
): PollApplyResult {
  if (!current || current.thread.id !== poll.threadId) {
    return { thread: current, turnFinished: false, needsRefresh: false };
  }

  const wasActive =
    current.thread.runState === "running" ||
    current.thread.runState === "waiting" ||
    current.thread.runState === "cancelling";

  const turns = current.turns.slice();
  const ensureLastTurn = (): number => {
    if (turns.length === 0) {
      const created: AntigravityThreadTurn = {
        id: current.activeTurnId || "turn-1",
        index: 0,
        status: poll.runState,
        createdAt: new Date().toISOString(),
        items: [],
      };
      turns.push(created);
      return 0;
    }
    return turns.length - 1;
  };

  for (const event of poll.events) {
    if (event.type === "step" && event.item) {
      if (event.item.kind === "user_message") {
        const alreadyExists = turns.some((turn) =>
          turn.items.some((item) => item.id === event.item!.id),
        );
        if (!alreadyExists) {
          const idx =
            turns.length > 0 ? turns[turns.length - 1]!.index + 1 : 0;
          turns.push({
            id: `turn-${idx + 1}`,
            index: idx,
            status: poll.runState,
            createdAt: event.timestamp ?? new Date().toISOString(),
            items: [event.item],
          });
        }
      } else {
        const lastIdx = ensureLastTurn();
        const lastTurn = turns[lastIdx]!;
        turns[lastIdx] = {
          ...lastTurn,
          model: event.item.model ?? lastTurn.model,
          items: upsertItem(lastTurn.items, event.item),
        };
      }
    } else if (event.type === "error" && event.text) {
      const lastIdx = ensureLastTurn();
      const lastTurn = turns[lastIdx]!;
      turns[lastIdx] = {
        ...lastTurn,
        status: "error",
        items: upsertItem(lastTurn.items, {
          id: `stream-error-${event.cursor}`,
          kind: "error",
          status: "error",
          title: "Error",
          text: event.text,
        }),
      };
    }
  }

  if (turns.length > 0) {
    const lastIdx = turns.length - 1;
    const lastTurn = turns[lastIdx]!;
    const nextTurnStatus =
      poll.runState === "running"
        ? "running"
        : poll.runState === "waiting"
          ? "waiting"
          : poll.runState === "cancelling"
            ? "cancelled"
            : lastTurn.status === "error"
              ? "error"
              : "completed";
    turns[lastIdx] = {
      ...lastTurn,
      status: nextTurnStatus,
    };
  }

  const isNowIdle = poll.runState === "idle" && poll.pendingApprovals.length === 0;
  const activeTurnId = !isNowIdle && turns.length > 0 ? turns[turns.length - 1]!.id : undefined;
  const nextContextUsage = poll.contextUsage
    ? { ...current.contextUsage, ...poll.contextUsage }
    : current.contextUsage;

  return {
    thread: {
      ...current,
      daemonRunning: poll.daemonRunning,
      thread: {
        ...current.thread,
        runState: poll.runState,
        updatedAt: new Date().toISOString(),
      },
      turns,
      totalTurns: Math.max(
        current.totalTurns,
        turns.length > 0 ? turns[turns.length - 1]!.index + 1 : 0,
        turns.length,
      ),
      activeTurnId,
      pendingApprovals: poll.pendingApprovals,
      contextUsage: nextContextUsage,
      cursor: Math.max(current.cursor, poll.cursor),
    },
    turnFinished: wasActive && isNowIdle,
    needsRefresh: Boolean(poll.needsRefresh),
  };
}

export function appendOptimisticTurn(
  current: AntigravityThreadRead | null,
  input: {
    homeId: string;
    threadId: string;
    prompt: string;
    title?: string;
    projectId?: string;
    workspace?: string;
    model?: string;
    cursor: number;
  },
): AntigravityThreadRead {
  const nowIso = new Date().toISOString();
  const lastLoadedIndex =
    current && current.turns.length > 0
      ? current.turns[current.turns.length - 1].index + 1
      : 0;
  const nextIndex = current
    ? Math.max(current.totalTurns, lastLoadedIndex, current.turns.length)
    : 0;
  const turnId = `optimistic-turn-${nextIndex + 1}-${Date.now()}`;
  const nextTurn: AntigravityThreadTurn = {
    id: turnId,
    index: nextIndex,
    status: "running",
    createdAt: nowIso,
    model: input.model,
    items: [
      {
        id: `optimistic-user-${nextIndex + 1}`,
        kind: "user_message",
        status: "completed",
        text: input.prompt,
        createdAt: nowIso,
      },
    ],
  };

  if (current && current.thread.id === input.threadId) {
    const turns = [...current.turns, nextTurn];
    return {
      ...current,
      thread: {
        ...current.thread,
        runState: "running",
        updatedAt: nowIso,
      },
      turns,
      totalTurns: Math.max(current.totalTurns + 1, nextIndex + 1, turns.length),
      activeTurnId: turnId,
      cursor: Math.max(current.cursor, input.cursor),
    };
  }

  return {
    homeId: input.homeId,
    thread: {
      id: input.threadId,
      homeId: input.homeId,
      title: input.title || input.prompt.slice(0, 64),
      preview: input.prompt.slice(0, 120),
      projectId: input.projectId,
      workspace: input.workspace,
      workspaces: input.workspace ? [input.workspace] : undefined,
      runState: "running",
      archived: false,
      pinned: false,
      createdAt: nowIso,
      updatedAt: nowIso,
      source: "daemon",
    },
    daemonRunning: true,
    source: "daemon",
    turns: [nextTurn],
    totalTurns: 1,
    turnOffset: 0,
    hasMore: false,
    totalSteps: 1,
    activeTurnId: turnId,
    pendingApprovals: [],
    cursor: input.cursor,
  };
}
