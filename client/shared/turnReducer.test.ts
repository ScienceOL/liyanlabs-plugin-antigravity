import type { AntigravityThreadRead } from "./contract";
import { describe, expect, it } from "vitest";
import { appendOptimisticTurn, applyPollEvents } from "./turnReducer";

describe("antigravity turnReducer", () => {
  it("appends optimistic turn and applies streaming step updates + completion", () => {
    const initial = appendOptimisticTurn(null, {
      homeId: "default",
      threadId: "thr-1",
      prompt: "Analyze package",
      model: "MODEL_GEMINI_2_5_PRO",
      cursor: 0,
    });
    expect(initial.thread.runState).toBe("running");
    expect(initial.turns).toHaveLength(1);

    const stepApplied = applyPollEvents(initial, {
      homeId: "default",
      threadId: "thr-1",
      daemonRunning: true,
      runState: "running",
      active: true,
      cursor: 2,
      events: [
        {
          cursor: 1,
          type: "step",
          stepIndex: 1,
          item: {
            id: "step-1-thinking",
            kind: "reasoning",
            summary: "Checking files",
            text: "Checking files",
          },
        },
        {
          cursor: 2,
          type: "step",
          stepIndex: 1,
          item: {
            id: "step-1-assistant",
            kind: "assistant_message",
            text: "Analysis ready.",
          },
        },
      ],
      pendingApprovals: [],
      contextUsage: { estimatedTokensUsed: 2048, maxContextTokens: 1000000 },
    });
    expect(stepApplied.turnFinished).toBe(false);
    expect(stepApplied.thread?.turns[0]?.items).toHaveLength(3);
    expect(stepApplied.thread?.contextUsage?.estimatedTokensUsed).toBe(2048);

    const finished = applyPollEvents(stepApplied.thread, {
      homeId: "default",
      threadId: "thr-1",
      daemonRunning: true,
      runState: "idle",
      active: false,
      cursor: 3,
      events: [{ cursor: 3, type: "status", status: "idle" }],
      pendingApprovals: [],
    });
    expect(finished.turnFinished).toBe(true);
    expect(finished.thread?.thread.runState).toBe("idle");
    expect(finished.thread?.activeTurnId).toBeUndefined();
  });

  it("tracks waiting approvals accurately", () => {
    const base = appendOptimisticTurn(null, {
      homeId: "default",
      threadId: "thr-2",
      prompt: "Run command",
      cursor: 0,
    });
    const waiting = applyPollEvents(base, {
      homeId: "default",
      threadId: "thr-2",
      daemonRunning: true,
      runState: "waiting",
      active: true,
      cursor: 1,
      events: [{ cursor: 1, type: "waiting" }],
      pendingApprovals: [
        {
          approvalId: "run_command|traj-1|1",
          kind: "run_command",
          supported: true,
          stepIndex: 1,
          title: "Approve command",
          command: "go test ./...",
          allowedDecisions: ["allow", "decline"],
        },
      ],
    });
    expect(waiting.turnFinished).toBe(false);
    expect(waiting.thread?.pendingApprovals).toHaveLength(1);
    expect(waiting.thread?.turns[0]?.status).toBe("waiting");
  });

  it("assigns monotonic turn index on tail-sliced threads", () => {
    const sliced: AntigravityThreadRead = {
      homeId: "home-1",
      daemonRunning: true,
      source: "daemon",
      thread: {
        id: "conv-long",
        homeId: "home-1",
        title: "Long",
        runState: "idle",
        archived: false,
        pinned: false,
        source: "daemon",
      },
      turns: [
        {
          id: "turn-64",
          index: 63,
          status: "completed",
          items: [
            { id: "u-64", kind: "user_message", text: "Last" },
            { id: "a-64", kind: "assistant_message", text: "Reply" },
          ],
        },
      ],
      totalTurns: 64,
      turnOffset: 63,
      hasMore: true,
      totalSteps: 2058,
      pendingApprovals: [],
      cursor: 10,
    };

    const next = appendOptimisticTurn(sliced, {
      homeId: "home-1",
      threadId: "conv-long",
      prompt: "Follow up",
      cursor: 10,
    });
    expect(next.turns[next.turns.length - 1]?.index).toBe(64);
    expect(next.totalTurns).toBe(65);
  });
});
