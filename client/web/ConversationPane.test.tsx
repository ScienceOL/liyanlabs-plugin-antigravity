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

describe("AntigravityWorkspaceView history rendering", () => {
  it("renders assistant Markdown, groups 4+ traces, resolves default model display name, and shows remaining earlier count", async () => {
    const richRead = {
      homeId: "default",
      daemonRunning: true,
      source: "daemon",
      thread: {
        id: "conv-rich",
        homeId: "default",
        title: "Rich Markdown Thread",
        runState: "idle",
        archived: false,
        pinned: false,
        stepCount: 25,
        source: "daemon",
      },
      turns: [
        {
          id: "turn-20",
          index: 19,
          status: "completed",
          items: [
            { id: "u-20", kind: "user_message", text: "Summarize status" },
            { id: "t-1", kind: "reasoning", summary: "Checking build" },
            {
              id: "t-2",
              kind: "file_view",
              filePath: "/repo/main.go",
              summary: "L1-L20",
            },
            {
              id: "t-3",
              kind: "command",
              command: "go test ./...",
              exitCode: 0,
              output: "ok",
            },
            {
              id: "t-4",
              kind: "web_search",
              query: "antigravity docs",
              summary: "Found docs",
            },
            {
              id: "a-20",
              kind: "assistant_message",
              text: "## Summary\n\nAll **checks** passed.\n\n```go\nfmt.Println(\"ok\")\n```",
            },
          ],
        },
      ],
      totalTurns: 20,
      turnOffset: 19,
      hasMore: true,
      totalSteps: 25,
      pendingApprovals: [],
      cursor: 5,
    };

    const { ctx, dispose } = createMockContext(
      async (call) => {
        switch (call.toolName) {
          case "antigravity.overview":
            return jsonResult({
              daemonRunning: true,
              selectedHomeId: "default",
              homes: [
                {
                  homeId: "default",
                  kind: "local",
                  label: "Local",
                  path: "/home/dev/.gemini/antigravity",
                  exists: true,
                  daemonRunning: true,
                  offlineStoreAvailable: true,
                  threadCount: 1,
                },
              ],
              projects: [],
              userSettings: {},
            });
          case "antigravity.models.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              defaultModel: "MODEL_PLACEHOLDER_M437",
              models: [
                {
                  id: "MODEL_PLACEHOLDER_M437",
                  displayName: "Gemini Neon (Extra High)",
                },
              ],
            });
          case "antigravity.threads.list":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              total: 1,
              items: [richRead.thread],
              projects: [],
              workspaces: [],
            });
          case "antigravity.account.status":
            return jsonResult({
              homeId: "default",
              daemonRunning: true,
              account: { hasValidAuth: true },
              billingMode: "subscription",
              quotaAvailable: false,
              buckets: [],
              localStats: {
                totalThreads: 1,
                totalTokens: 100,
                inputTokens: 60,
                outputTokens: 40,
                cacheReadTokens: 0,
                peakDayTokens: 100,
                daily: [],
              },
              fetchedAt: "2026-12-21T10:00:00Z",
            });
          case "antigravity.thread.read":
            return jsonResult(richRead);
          default:
            return jsonResult({});
        }
      },
      async () => jsonResult({}),
    );

    const { container } = render(<AntigravityWorkspaceView context={ctx} />);

    // Select the thread from the Hub list
    await waitFor(() => {
      expect(screen.getByText("Rich Markdown Thread")).toBeTruthy();
    });
    fireEvent.click(screen.getByText("Rich Markdown Thread"));

    await waitFor(() => {
      expect(screen.getByRole("heading", { level: 2, name: "Summary" })).toBeTruthy();
    });
    expect(container.querySelector(".ag-plugin-md-strong")?.textContent).toBe("checks");
    expect(container.querySelector("pre code")?.textContent).toContain(
      'fmt.Println("ok")',
    );
    expect(screen.getByText(/Load earlier turns \(19 earlier\)/i)).toBeTruthy();

    // 4 consecutive traces collapsed into a single trace group
    const groupBtn = screen.getByRole("button", { name: /4 steps/i });
    expect(groupBtn.getAttribute("aria-expanded")).toBe("false");
    fireEvent.click(groupBtn);
    expect(groupBtn.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText(/main\.go \(L1-L20\)/i)).toBeTruthy();

    // Default model selector resolves placeholder ID to human displayName
    expect(screen.getByText("Gemini Neon (Extra High)")).toBeTruthy();
    expect(screen.queryByText("MODEL_PLACEHOLDER_M437")).toBeNull();
    dispose();
  });
});
