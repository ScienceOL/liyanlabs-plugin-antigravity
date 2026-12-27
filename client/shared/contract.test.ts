import { describe, expect, it } from "vitest";
import {
  decodeAccountStatus,
  decodeModelsList,
  decodeOverview,
  decodeThreadRead,
  decodeThreadsList,
  decodeTurnPoll,
  decodeTurnStart,
} from "./contract";
import { parseAntigravityAddress, threadAddress, workspaceAddress } from "./panel";

function okJson(json: Record<string, unknown>) {
  return { content: [{ type: "json" as const, json }], isError: false };
}

describe("antigravity contract decoders", () => {
  it("decodes overview and homes cleanly", () => {
    const overview = decodeOverview(
      okJson({
        connected: true,
        defaultHomeId: "default",
        homes: [
          {
            homeId: "default",
            label: "Antigravity",
            kind: "default",
            path: "/home/user/.gemini/antigravity",
            exists: true,
            daemonRunning: true,
            lsVersion: "2.41.1",
            offlineStoreAvailable: true,
            threadCount: 12,
          },
        ],
        projects: [{ id: "p1", name: "Core", workspacePath: "/work/core" }],
        userSettings: { permissionPreset: "balanced", enableTerminalSandbox: true },
      }),
    );
    expect(overview.connected).toBe(true);
    expect(overview.homes).toHaveLength(1);
    expect(overview.homes[0]?.lsVersion).toBe("2.41.1");
    expect(overview.projects[0]?.name).toBe("Core");
  });

  it("preserves GCP PAYG quotaAvailable=false without faking 0% buckets", () => {
    const paygo = decodeAccountStatus(
      okJson({
        homeId: "default",
        daemonRunning: true,
        account: {
          email: "user@example.com",
          tierId: "agy-business-paygo-tier",
          tierName: "Agent Platform",
          usesGcpTos: true,
          hasValidAuth: true,
        },
        billingMode: "gcp_paygo",
        quotaAvailable: false,
        buckets: [],
        localStats: {
          totalThreads: 5,
          totalTokens: 12500,
          inputTokens: 10000,
          outputTokens: 2500,
          cacheReadTokens: 4000,
          peakDayTokens: 6000,
          daily: [{ date: "2026-12-27", tokens: 6000 }],
        },
        fetchedAt: "2026-12-27T10:00:00Z",
      }),
    );
    expect(paygo.billingMode).toBe("gcp_paygo");
    expect(paygo.quotaAvailable).toBe(false);
    expect(paygo.buckets).toEqual([]);
    expect(paygo.promptCredits).toBeUndefined();
    expect(paygo.localStats.totalTokens).toBe(12500);
  });

  it("decodes subscription buckets, models, threads, thread read, and poll", () => {
    const sub = decodeAccountStatus(
      okJson({
        homeId: "default",
        daemonRunning: true,
        account: { hasValidAuth: true },
        billingMode: "subscription",
        quotaAvailable: true,
        buckets: [
          {
            bucketId: "pro",
            displayName: "Gemini 2.5 Pro",
            remainingFraction: 0.75,
            usedPercent: 25,
          },
        ],
        promptCredits: { available: 420, monthly: 500 },
        localStats: { totalThreads: 1, totalTokens: 100, daily: [] },
        fetchedAt: "2026-12-27T10:00:00Z",
      }),
    );
    expect(sub.quotaAvailable).toBe(true);
    expect(sub.buckets[0]?.usedPercent).toBe(25);
    expect(sub.promptCredits?.available).toBe(420);

    const models = decodeModelsList(
      okJson({
        homeId: "default",
        daemonRunning: true,
        defaultModel: "MODEL_GEMINI_2_5_PRO",
        models: [
          {
            id: "MODEL_GEMINI_2_5_PRO",
            displayName: "Gemini 2.5 Pro",
            supportsThinking: true,
            isDefault: true,
          },
        ],
      }),
    );
    expect(models.defaultModel).toBe("MODEL_GEMINI_2_5_PRO");
    expect(models.models[0]?.supportsThinking).toBe(true);

    const list = decodeThreadsList(
      okJson({
        homeId: "default",
        daemonRunning: true,
        items: [
          {
            id: "t1",
            homeId: "default",
            title: "Build release",
            runState: "running",
            archived: false,
            pinned: true,
          },
        ],
        total: 1,
        projects: [],
        workspaces: ["/work/a"],
      }),
    );
    expect(list.items[0]?.pinned).toBe(true);
    expect(list.items[0]?.runState).toBe("running");

    const read = decodeThreadRead(
      okJson({
        homeId: "default",
        thread: {
          id: "t1",
          homeId: "default",
          title: "Build release",
          runState: "waiting",
          archived: false,
          pinned: false,
        },
        daemonRunning: true,
        source: "daemon",
        turns: [
          {
            id: "turn-1",
            index: 0,
            status: "waiting",
            items: [{ id: "u1", kind: "user_message", text: "Run tests" }],
          },
        ],
        totalTurns: 1,
        turnOffset: 0,
        hasMore: false,
        totalSteps: 2,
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
        cursor: 3,
      }),
    );
    expect(read.pendingApprovals[0]?.kind).toBe("run_command");

    const poll = decodeTurnPoll(
      okJson({
        homeId: "default",
        threadId: "t1",
        daemonRunning: true,
        runState: "running",
        active: true,
        cursor: 4,
        events: [{ cursor: 4, type: "status", status: "running" }],
        pendingApprovals: [],
      }),
    );
    expect(poll.cursor).toBe(4);

    const started = decodeTurnStart(
      okJson({
        homeId: "default",
        threadId: "t2",
        runState: "running",
        accepted: true,
        cursor: 0,
      }),
    );
    expect(started.threadId).toBe("t2");
  });

  it("throws descriptive errors for error tool replies and validates deep links", () => {
    expect(() =>
      decodeOverview({
        isError: true,
        content: [{ type: "text", text: "Antigravity daemon offline" }],
      }),
    ).toThrow("Antigravity daemon offline");

    expect(parseAntigravityAddress(workspaceAddress)).toEqual({
      kind: "workspace",
    });
    const link = threadAddress("wsl:ubuntu", "thread/1");
    expect(parseAntigravityAddress(link)).toEqual({
      kind: "thread",
      homeId: "wsl:ubuntu",
      threadId: "thread/1",
    });
    expect(
      parseAntigravityAddress("liyanlabs-resource://other/workspace"),
    ).toBeNull();
  });
});
