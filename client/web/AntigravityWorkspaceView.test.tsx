import {
  act,
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type {
  AntigravityClientContext,
  ClientModuleToolCall,
  ClientModuleToolResult,
  ResourceProvider,
  ResourceSnapshot,
} from "../shared/hostTypes";
import { registerAntigravityResources } from "../shared/resources";
import { AntigravitySettingsView } from "./AntigravitySettingsView";
import { AntigravityWorkspaceView } from "./AntigravityWorkspaceView";
import { apply } from "./index";
import { setTestLocale } from "./testPluginUiMock";

function jsonResult(value: unknown): ClientModuleToolResult {
  return {
    content: [{ type: "text", text: JSON.stringify(value) }],
    isError: false,
  };
}

const emptySnapshot: ResourceSnapshot<unknown> = {
  status: "none",
  value: undefined,
  failure: undefined,
};

function createMockContext(
  onCall: (input: ClientModuleToolCall) => Promise<ClientModuleToolResult>,
  onAction: (input: ClientModuleToolCall) => Promise<ClientModuleToolResult>,
) {
  const controller = new AbortController();
  const providers = new Map<string, ResourceProvider>();
  const store = new Map<string, ResourceSnapshot<unknown>>();
  const listeners = new Map<string, Set<() => void>>();
  const inflight = new Set<string>();

  function notify(address: string) {
    listeners.get(address)?.forEach((listener) => listener());
  }

  function setSnapshot(address: string, snapshot: ResourceSnapshot<unknown>) {
    store.set(address, snapshot);
    notify(address);
  }

  const ctx: AntigravityClientContext = {
    signal: controller.signal,
    effect(factory) {
      const cleanupFn = factory();
      return async () => {
        if (typeof cleanupFn === "function") await cleanupFn();
      };
    },
    resources: {
      register(provider) {
        providers.set(provider.protocol, provider);
        return async () => {
          providers.delete(provider.protocol);
        };
      },
      source<Value>(address: string) {
        return {
          getSnapshot: () =>
            (store.get(address) as ResourceSnapshot<Value> | undefined) ??
            (emptySnapshot as ResourceSnapshot<Value>),
          subscribe: (listener: () => void) => {
            let set = listeners.get(address);
            if (!set) {
              set = new Set();
              listeners.set(address, set);
            }
            set.add(listener);
            return () => {
              set?.delete(listener);
            };
          },
        };
      },
      pin(address: string, signal: AbortSignal) {
        if (inflight.has(address) || store.get(address)?.status === "live") {
          return () => {};
        }
        const parsed = new URL(address);
        const provider = providers.get(parsed.host);
        if (!provider) return () => {};
        inflight.add(address);
        setSnapshot(address, {
          status: "loading",
          value: store.get(address)?.value,
          failure: undefined,
        });
        const merged = new AbortController();
        const abort = () => merged.abort();
        signal.addEventListener("abort", abort, { once: true });
        void (async () => {
          try {
            for await (const frame of provider.open(address, {
              signal: merged.signal,
            })) {
              if (merged.signal.aborted) break;
              if (frame.ok) {
                setSnapshot(address, {
                  status: "live",
                  value: frame.value,
                  failure: undefined,
                });
              } else {
                setSnapshot(address, {
                  status: "failed",
                  value: undefined,
                  failure: frame.error,
                });
              }
            }
          } catch (failure) {
            if (!merged.signal.aborted) {
              setSnapshot(address, {
                status: "failed",
                value: undefined,
                failure,
              });
            }
          } finally {
            inflight.delete(address);
          }
        })();
        return () => {
          signal.removeEventListener("abort", abort);
          merged.abort();
        };
      },
    },
    tools: {
      call: (input) => onCall(input),
      callAction: (input) => onAction(input),
    },
  };

  registerAntigravityResources(ctx);
  return { ctx, dispose: () => controller.abort() };
}

afterEach(() => {
  cleanup();
  setTestLocale("en");
});

describe("AntigravityWorkspaceView", () => {
  it("renders GCP PAYG Hub accurately without fake 0% bars, supports Hub startThread and row management", async () => {
    const actionsCalled: Array<{
      toolName: string;
      args: Record<string, unknown>;
    }> = [];
    const readQueries: Array<{
      toolName: string;
      args: Record<string, unknown>;
    }> = [];

    const threadSummary = {
      id: "conv-1",
      homeId: "default",
      title: "Refactor auth flow",
      preview: "Inspect token refresh logic",
      projectId: "proj-core",
      projectName: "CoreAPI",
      workspace: "/workspace/core-api",
      runState: "idle",
      stepCount: 6,
      archived: false,
      pinned: false,
      createdAt: "2026-12-20T10:00:00Z",
      updatedAt: "2026-12-21T10:00:00Z",
      source: "daemon",
    };

    const { ctx, dispose } = createMockContext(
      async (input) => {
        readQueries.push({ toolName: input.toolName, args: input.arguments });
        switch (input.toolName) {
          case "antigravity.overview":
            return jsonResult({
              connected: true,
              defaultHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  label: "Antigravity",
                  kind: "default",
                  path: "/home/dev/.gemini/antigravity",
                  exists: true,
                  daemonRunning: true,
                  daemonKind: "hub",
                  lsVersion: "1.42.0",
                  offlineStoreAvailable: true,
                  threadCount: 5,
                },
              ],
              projects: [
                {
                  id: "proj-core",
                  name: "CoreAPI",
                  workspacePath: "/workspace/core-api",
                  defaultBranch: "main",
                },
              ],
              userSettings: {
                autoExecutionPolicy: "AUTO_EXECUTION_POLICY_SAFE",
                permissionPreset: "balanced",
                enableTerminalSandbox: true,
                gcpRegion: "us-central1",
              },
            });
          case "antigravity.account.status":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              lsVersion: "1.42.0",
              account: {
                email: "dev@example.com",
                name: "Dev",
                tierName: "Antigravity Business PAYG",
                tierId: "agy-business-paygo-tier",
                projectId: "gcp-proj-123",
                hasValidAuth: true,
              },
              billingMode: "gcp_paygo",
              quotaAvailable: false,
              buckets: [],
              localStats: {
                totalThreads: 5,
                totalTokens: 92400,
                inputTokens: 60000,
                outputTokens: 32400,
                cacheReadTokens: 12000,
                peakDayTokens: 42000,
                daily: [
                  { date: "2026-12-20", tokens: 50400 },
                  { date: "2026-12-21", tokens: 42000 },
                ],
              },
              fetchedAt: "2026-12-21T10:00:00Z",
            });
          case "antigravity.models.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              defaultModel: "MODEL_PLACEHOLDER_M26",
              models: [
                {
                  id: "MODEL_PLACEHOLDER_M26",
                  displayName: "Gemini 3 Pro",
                  supportsImages: true,
                  supportsThinking: true,
                  isDefault: true,
                },
                {
                  id: "MODEL_CLAUDE_SONNET",
                  displayName: "Claude Sonnet",
                },
              ],
            });
          case "antigravity.threads.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              items: [threadSummary],
              total: 1,
              projects: [
                {
                  id: "proj-core",
                  name: "CoreAPI",
                  workspacePath: "/workspace/core-api",
                },
              ],
              workspaces: ["/workspace/core-api"],
            });
          case "antigravity.turn.poll":
            return jsonResult({
              homeId: "default",
              threadId: String(input.arguments.threadId),
              daemonRunning: true,
              runState: "idle",
              active: false,
              cursor: 1,
              events: [],
              pendingApprovals: [],
            });
          default:
            return jsonResult({});
        }
      },
      async (input) => {
        actionsCalled.push({ toolName: input.toolName, args: input.arguments });
        if (input.toolName === "antigravity.thread.manage") {
          return jsonResult({
            homeId: "default",
            threadId: String(input.arguments.threadId),
            action: String(input.arguments.action),
            title: input.arguments.title,
            archived: input.arguments.action === "archive",
            pinned: input.arguments.action === "pin",
            updated: true,
          });
        }
        if (input.toolName === "antigravity.thread.start") {
          return jsonResult({
            homeId: "default",
            threadId: "conv-new",
            title: "Audit CI pipeline",
            projectId: input.arguments.projectId,
            workspace: input.arguments.cwd,
            model: input.arguments.model,
            runState: "running",
            accepted: true,
            cursor: 0,
          });
        }
        return jsonResult({});
      },
    );

    render(<AntigravityWorkspaceView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText("Refactor auth flow")).toBeTruthy();
      expect(screen.getByText("Antigravity Business PAYG")).toBeTruthy();
      expect(
        screen.getByText("Metered via GCP Pay-as-you-go (no fixed window quota)"),
      ).toBeTruthy();
    });

    expect(screen.queryByText(/0% used/i)).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "14-day stats" }));
    await waitFor(() => {
      expect(screen.getByText("Last 14 days (local)")).toBeTruthy();
      expect(screen.getByText("92.4K")).toBeTruthy();
    });

    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Rename" }));
    const renameInput = screen.getByPlaceholderText("Thread title");
    fireEvent.change(renameInput, { target: { value: "Auth overhaul" } });
    fireEvent.click(screen.getByRole("button", { name: "Save" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "antigravity.thread.manage" &&
            entry.args.action === "rename" &&
            entry.args.title === "Auth overhaul",
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByRole("button", { name: "More actions" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Pin" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "antigravity.thread.manage" &&
            entry.args.action === "pin",
        ),
      ).toBe(true);
    });

    fireEvent.click(screen.getByRole("button", { name: "Archived" }));
    await waitFor(() => {
      expect(
        readQueries.some(
          (entry) =>
            entry.toolName === "antigravity.threads.list" &&
            entry.args.archived === true,
        ),
      ).toBe(true);
    });

    const promptBox = screen.getByPlaceholderText(
      "Start a new Antigravity conversation…",
    );
    fireEvent.change(promptBox, { target: { value: "Audit CI pipeline" } });
    fireEvent.click(screen.getByRole("button", { name: "Send" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "antigravity.thread.start" &&
            entry.args.prompt === "Audit CI pipeline",
        ),
      ).toBe(true);
    });

    dispose();
  });

  it("opens a focused thread with subscription quota meters, trace disclosures, approvals, browser-setup fallback, and stops polling when idle", async () => {
    const actionsCalled: Array<{
      toolName: string;
      args: Record<string, unknown>;
    }> = [];
    let pollCount = 0;

    const runningThread = {
      id: "conv-live",
      homeId: "default",
      title: "Fix deploy script",
      preview: "Running tests",
      workspace: "/workspace/deploy",
      runState: "waiting",
      archived: false,
      pinned: true,
      updatedAt: "2026-12-21T10:00:00Z",
      source: "daemon",
    };

    const { ctx, dispose } = createMockContext(
      async (input) => {
        switch (input.toolName) {
          case "antigravity.overview":
            return jsonResult({
              connected: true,
              defaultHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  label: "Antigravity",
                  kind: "default",
                  path: "/home/dev/.gemini/antigravity",
                  exists: true,
                  daemonRunning: true,
                  lsVersion: "1.42.0",
                  offlineStoreAvailable: true,
                  threadCount: 1,
                },
              ],
              projects: [],
              userSettings: {},
            });
          case "antigravity.account.status":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              lsVersion: "1.42.0",
              account: {
                email: "pro@example.com",
                hasValidAuth: true,
              },
              billingMode: "subscription",
              quotaAvailable: true,
              planName: "Antigravity Pro",
              buckets: [
                {
                  bucketId: "b-pro",
                  displayName: "Pro models",
                  window: "5h",
                  remainingFraction: 0.65,
                  usedPercent: 35,
                },
              ],
              promptCredits: { available: 420, monthly: 500 },
              localStats: {
                totalThreads: 3,
                totalTokens: 24000,
                inputTokens: 15000,
                outputTokens: 9000,
                cacheReadTokens: 0,
                peakDayTokens: 12000,
                daily: [{ date: "2026-12-21", tokens: 12000 }],
              },
              fetchedAt: "2026-12-21T10:00:00Z",
            });
          case "antigravity.models.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              defaultModel: "MODEL_PRO",
              models: [{ id: "MODEL_PRO", displayName: "Gemini Pro" }],
            });
          case "antigravity.threads.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              items: [runningThread],
              total: 1,
              projects: [],
              workspaces: ["/workspace/deploy"],
            });
          case "antigravity.thread.read":
            return jsonResult({
              homeId: "default",
              thread: runningThread,
              daemonRunning: true,
              source: "daemon",
              trajectoryId: "traj-1",
              turns: [
                {
                  id: "turn-0",
                  index: 0,
                  status: "running",
                  items: [
                    { id: "u-0", kind: "user_message", text: "Deploy staging" },
                    {
                      id: "cmd-1",
                      kind: "command",
                      command: "go test ./...",
                      output: "PASS",
                      exitCode: 0,
                    },
                  ],
                },
              ],
              totalTurns: 1,
              turnOffset: 0,
              hasMore: false,
              totalSteps: 2,
              pendingApprovals: [
                {
                  approvalId: "run_command:traj-1:2",
                  kind: "run_command",
                  supported: true,
                  trajectoryId: "traj-1",
                  stepIndex: 2,
                  title: "Run deploy script",
                  command: "./deploy.sh",
                  allowedDecisions: ["allow", "decline"],
                },
                {
                  approvalId: "browser_setup:traj-1:3",
                  kind: "browser_setup",
                  supported: false,
                  unsupportedReason:
                    "Open Antigravity App on this device to complete browser setup.",
                  trajectoryId: "traj-1",
                  stepIndex: 3,
                  title: "Browser authorization",
                  allowedDecisions: [],
                },
              ],
              contextUsage: {
                estimatedTokensUsed: 18000,
                maxContextTokens: 200000,
              },
              cursor: 1,
            });
          case "antigravity.turn.poll":
            pollCount += 1;
            return jsonResult({
              homeId: "default",
              threadId: "conv-live",
              daemonRunning: true,
              runState: "idle",
              active: false,
              cursor: 2,
              events: [
                {
                  cursor: 2,
                  type: "step",
                  stepIndex: 4,
                  item: {
                    id: "step-4",
                    stepIndex: 4,
                    kind: "assistant_message",
                    text: "Deployment finished cleanly.",
                  },
                },
              ],
              pendingApprovals: [],
            });
          default:
            return jsonResult({});
        }
      },
      async (input) => {
        actionsCalled.push({ toolName: input.toolName, args: input.arguments });
        return jsonResult({
          homeId: "default",
          threadId: "conv-live",
          approvalId: input.arguments.approvalId,
          handled: true,
        });
      },
    );

    render(<AntigravityWorkspaceView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText("35% used")).toBeTruthy();
      expect(screen.getByText("420 / 500")).toBeTruthy();
    });

    fireEvent.click(screen.getByText("Fix deploy script"));

    await waitFor(() => {
      expect(screen.getByRole("button", { name: "All threads" })).toBeTruthy();
      expect(screen.getByText("Run deploy script")).toBeTruthy();
      expect(
        screen.getByText(
          "Open Antigravity App on this device to complete browser setup.",
        ),
      ).toBeTruthy();
    });

    const cmdTrace = screen.getByRole("button", {
      name: /Command.*go test/i,
    });
    expect(cmdTrace.getAttribute("aria-expanded")).toBe("false");
    expect(screen.queryByText("$ go test ./...")).toBeNull();
    fireEvent.click(cmdTrace);
    expect(cmdTrace.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText("$ go test ./...")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Allow" }));
    await waitFor(() => {
      expect(
        actionsCalled.some(
          (entry) =>
            entry.toolName === "antigravity.approval.respond" &&
            entry.args.approvalId === "run_command:traj-1:2" &&
            entry.args.decision === "allow",
        ),
      ).toBe(true);
    });

    await waitFor(
      () => {
        expect(screen.getByText("Deployment finished cleanly.")).toBeTruthy();
      },
      { timeout: 2500 },
    );
    const pollsAtDone = pollCount;
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 650));
    });
    expect(pollCount).toBe(pollsAtDone);

    fireEvent.click(screen.getByRole("button", { name: "Account & quota" }));
    await waitFor(() => {
      expect(
        screen.getByRole("dialog", { name: "Account & quota" }),
      ).toBeTruthy();
      expect(screen.getByText("pro@example.com")).toBeTruthy();
    });

    dispose();
  });

  it("displays offline daemon banner and read-only transcript mode cleanly", async () => {
    const { ctx, dispose } = createMockContext(
      async (input) => {
        switch (input.toolName) {
          case "antigravity.overview":
            return jsonResult({
              connected: false,
              defaultHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  label: "Antigravity",
                  kind: "default",
                  path: "/home/dev/.gemini/antigravity",
                  exists: true,
                  daemonRunning: false,
                  offlineStoreAvailable: true,
                  threadCount: 1,
                },
              ],
              projects: [],
              userSettings: {},
            });
          case "antigravity.account.status":
            return jsonResult({
              homeId: "default",
              daemonRunning: false,
              account: { hasValidAuth: false },
              billingMode: "unknown",
              quotaAvailable: false,
              buckets: [],
              localStats: {
                totalThreads: 1,
                totalTokens: 5000,
                inputTokens: 3000,
                outputTokens: 2000,
                cacheReadTokens: 0,
                peakDayTokens: 5000,
                daily: [],
              },
              fetchedAt: "2026-12-21T10:00:00Z",
            });
          case "antigravity.models.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: false,
              models: [],
            });
          case "antigravity.threads.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: false,
              items: [
                {
                  id: "offline-1",
                  homeId: "default",
                  title: "Saved offline chat",
                  runState: "idle",
                  archived: false,
                  pinned: false,
                  source: "sqlite",
                },
              ],
              total: 1,
              projects: [],
              workspaces: [],
            });
          case "antigravity.thread.read":
            return jsonResult({
              homeId: "default",
              thread: {
                id: "offline-1",
                homeId: "default",
                title: "Saved offline chat",
                runState: "idle",
                archived: false,
                pinned: false,
                source: "transcript",
              },
              daemonRunning: false,
              source: "transcript",
              turns: [
                {
                  id: "t-0",
                  index: 0,
                  status: "done",
                  items: [
                    { id: "u-0", kind: "user_message", text: "Hello offline" },
                    {
                      id: "a-0",
                      kind: "assistant_message",
                      text: "Loaded from transcript_full.jsonl",
                    },
                  ],
                },
              ],
              totalTurns: 1,
              turnOffset: 0,
              hasMore: false,
              totalSteps: 2,
              pendingApprovals: [],
              cursor: 0,
            });
          default:
            return jsonResult({});
        }
      },
      async () => {
        throw new Error("Offline mode must not trigger actions");
      },
    );

    render(<AntigravityWorkspaceView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText(/Antigravity daemon is offline/)).toBeTruthy();
      expect(screen.getByText("Saved offline chat")).toBeTruthy();
    });

    const offlineComposer = screen.getByPlaceholderText(
      "Open Antigravity App on this device to send messages…",
    ) as HTMLTextAreaElement;
    expect(offlineComposer.disabled).toBe(true);

    fireEvent.click(screen.getByText("Saved offline chat"));
    await waitFor(() => {
      expect(
        screen.getByText(
          "Showing offline local transcript (daemon not running).",
        ),
      ).toBeTruthy();
      expect(
        screen.getByText("Loaded from transcript_full.jsonl"),
      ).toBeTruthy();
    });

    dispose();
  });

  it("renders AntigravitySettingsView with daemon, homes, projects, and user settings", async () => {
    const { ctx, dispose } = createMockContext(
      async (input) => {
        expect(input.toolName).toBe("antigravity.overview");
        return jsonResult({
          connected: true,
          defaultHomeId: "default",
          homes: [
            {
              homeId: "default",
              label: "Antigravity",
              kind: "default",
              path: "/home/dev/.gemini/antigravity",
              exists: true,
              daemonRunning: true,
              daemonKind: "hub",
              lsVersion: "1.42.5",
              offlineStoreAvailable: true,
              threadCount: 12,
            },
          ],
          projects: [
            {
              id: "p-1",
              name: "LiyanCore",
              workspacePath: "/code/liyan",
              defaultBranch: "main",
            },
          ],
          userSettings: {
            permissionPreset: "strict",
            enableTerminalSandbox: true,
          },
        });
      },
      async () => {
        throw new Error("settings view must not call actions");
      },
    );

    render(<AntigravitySettingsView context={ctx} />);

    await waitFor(() => {
      expect(screen.getByText("Connected")).toBeTruthy();
      expect(screen.getByText("LS v1.42.5")).toBeTruthy();
      expect(screen.getByText("LiyanCore")).toBeTruthy();
      expect(screen.getByText("SQLite history ready")).toBeTruthy();
    });

    dispose();
  });

  it("injects theme-aware scrollbar styling and cleans up on dispose", async () => {
    const cleanups: Array<() => void | Promise<void>> = [];
    const controller = new AbortController();
    const registeredPanels: string[] = [];
    let settingsRegistered = false;

    apply({
      signal: controller.signal,
      effect: (factory) => {
        const cleanupFn = factory();
        if (typeof cleanupFn === "function") cleanups.push(cleanupFn);
        return async () => {
          if (typeof cleanupFn === "function") await cleanupFn();
        };
      },
      resources: {
        register: () => async () => {},
        source: () => ({
          getSnapshot: () => ({
            status: "loading",
            value: undefined,
            failure: undefined,
          }),
          subscribe: () => () => {},
        }),
        pin: () => () => {},
      },
      tools: {
        call: async () => jsonResult({}),
        callAction: async () => jsonResult({}),
      },
      sidebarRightTabs: {
        register: (definition) => {
          registeredPanels.push(definition.id);
          return async () => {};
        },
      },
      settings: {
        register: () => {
          settingsRegistered = true;
          return async () => {};
        },
      },
    });

    expect(registeredPanels).toEqual(["antigravity"]);
    expect(settingsRegistered).toBe(true);

    const styleNode = document.head.querySelector(
      'style[data-liyan-antigravity="true"]',
    );
    expect(styleNode).toBeTruthy();
    const css = styleNode?.textContent ?? "";
    expect(css).toContain("color-scheme:light");
    expect(css).toContain("color-scheme:dark");
    expect(css).toContain("::-webkit-scrollbar{width:8px;height:8px}");
    expect(css).toContain(
      "::-webkit-scrollbar-button{display:none;width:0;height:0}",
    );
    expect(css).toContain("@supports not selector(::-webkit-scrollbar)");
    expect(css).toContain("overscroll-behavior:contain");

    for (const cleanupFn of cleanups) {
      await cleanupFn();
    }
    expect(
      document.head.querySelector('style[data-liyan-antigravity="true"]'),
    ).toBeNull();
  });
});
