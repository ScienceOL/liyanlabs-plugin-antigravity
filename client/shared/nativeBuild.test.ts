// @vitest-environment node
import { execFileSync } from "node:child_process";
import {
  existsSync,
  mkdtempSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { createRequire } from "node:module";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { afterEach, describe, expect, it, vi } from "vitest";
import { buildClientModules } from "../build.mjs";
import type { OverviewSnapshot } from "./contractTypes";
import type {
  ClientModuleToolCall,
  ClientModuleToolResult,
  ResourceFrame,
  ResourceProvider,
} from "./hostTypes";
import { resourcePollIntervalMs } from "./resources";

const localRequire = createRequire(
  fileURLToPath(new URL("../../package.json", import.meta.url)),
);

const hermesBinaries: Partial<Record<NodeJS.Platform, string>> = {
  win32: path.join("hermesc", "win64-bin", "hermesc.exe"),
  darwin: path.join("hermesc", "osx-bin", "hermesc"),
  linux: path.join("hermesc", "linux64-bin", "hermesc"),
};

interface ClientModuleExports {
  apply(
    ctx: Record<string, unknown>,
    config?: Record<string, unknown>,
  ): void;
}

interface RegisteredClientModule {
  id: string;
  factory(resolver: (specifier: string) => unknown): ClientModuleExports;
}

function createNativePluginUiMock(): Record<string, unknown> {
  return {
    getLocale: () => "en",
    useTranslation: () => ({ i18n: { resolvedLanguage: "en" } }),
    View: () => null,
    Text: () => null,
    ScrollView: () => null,
    TextInput: () => null,
    Pressable: () => null,
    StyleSheet: {
      create: (styles: Record<string, unknown>) => styles,
      hairlineWidth: 1,
    },
    useThemeColors: () => ({ colors: {}, isDark: false }),
    Button: () => null,
    Select: () => null,
    Input: () => null,
    ProgressBar: () => null,
    SegmentedControl: () => null,
    CapsuleContentViewport: () => null,
    openExternalUrl: async () => true,
    spacing: { xs: 4, sm: 8, md: 12, lg: 16, xl: 20, "2xl": 24 },
    typography: {
      body: {},
      bodyMedium: {},
      bodySemibold: {},
      caption: {},
      captionMedium: {},
      footnote: {},
    },
  };
}

function makeOverviewToolResult(threadCount: number): ClientModuleToolResult {
  return {
    content: [],
    structuredContent: {
      connected: true,
      defaultHomeId: "default",
      homes: [
        {
          homeId: "default",
          label: "Default",
          kind: "default",
          path: "/home/dev/.gemini/antigravity",
          exists: true,
          daemonRunning: true,
          offlineStoreAvailable: true,
          threadCount,
        },
      ],
      projects: [],
      userSettings: {},
    },
    isError: false,
  };
}

describe("antigravity native Hermes bundle", () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it(
    "builds deterministic web/native artifacts and passes Babel and hermesc verification",
    async () => {
      const firstBuild = await buildClientModules({ write: false });
      const secondBuild = await buildClientModules({ write: false });

      expect(firstBuild.metadata).toEqual(secondBuild.metadata);
      expect(
        firstBuild.artifacts.map((artifact) => artifact.platform),
      ).toEqual(["web", "native"]);
      expect(firstBuild.artifacts[0]?.source).toBe(
        secondBuild.artifacts[0]?.source,
      );
      expect(firstBuild.artifacts[1]?.source).toBe(
        secondBuild.artifacts[1]?.source,
      );

      const nativeArtifact = firstBuild.artifacts.find(
        (artifact) => artifact.platform === "native",
      );
      expect(nativeArtifact).toBeDefined();
      if (!nativeArtifact) {
        throw new Error("Expected native artifact");
      }

      const babel = localRequire("@babel/core") as {
        transformSync(
          code: string,
          options: Record<string, unknown>,
        ): unknown;
      };
      const transformBlockScoping = localRequire(
        "@babel/plugin-transform-block-scoping",
      ) as unknown;

      expect(() =>
        babel.transformSync(nativeArtifact.source, {
          babelrc: false,
          configFile: false,
          plugins: [
            [transformBlockScoping, { throwIfClosureRequired: true }],
          ],
        }),
      ).not.toThrow();

      const relativeBinary = hermesBinaries[process.platform];
      if (relativeBinary) {
        const hermesPackageDir = path.dirname(
          localRequire.resolve("hermes-compiler/package.json"),
        );
        const hermesPath = path.join(hermesPackageDir, relativeBinary);
        expect(existsSync(hermesPath)).toBe(true);

        const tempDir = mkdtempSync(
          path.join(tmpdir(), "antigravity-native-build-test-"),
        );
        try {
          const rawInputPath = path.join(tempDir, "native.raw.js");
          const rawOutPath = path.join(tempDir, "native.raw.hbc");
          writeFileSync(rawInputPath, nativeArtifact.source, "utf8");
          execFileSync(hermesPath, [
            "-w",
            "-ferror-limit=1",
            "-max-diagnostic-width=100",
            "-emit-binary",
            "-out",
            rawOutPath,
            rawInputPath,
          ]);
          expect(statSync(rawOutPath).size).toBeGreaterThan(0);

          const wrappedInputPath = path.join(tempDir, "native.wrapped.js");
          const wrappedOutPath = path.join(tempDir, "native.wrapped.hbc");
          const wrappedSource = `(function(register){"use strict";\n${nativeArtifact.source}})`;
          writeFileSync(wrappedInputPath, wrappedSource, "utf8");
          execFileSync(hermesPath, [
            "-w",
            "-ferror-limit=1",
            "-max-diagnostic-width=100",
            "-emit-binary",
            "-out",
            wrappedOutPath,
            wrappedInputPath,
          ]);
          expect(statSync(wrappedOutPath).size).toBeGreaterThan(0);
        } finally {
          rmSync(tempDir, { recursive: true, force: true });
        }
      }
    },
    20_000,
  );

  it(
    "evaluates the native bundle via new Function and streams overview frames with error recovery and clean abort",
    async () => {
      const buildResult = await buildClientModules({ write: false });
      const nativeArtifact = buildResult.artifacts.find(
        (artifact) => artifact.platform === "native",
      );
      expect(nativeArtifact).toBeDefined();
      if (!nativeArtifact) {
        throw new Error("Expected native artifact");
      }

      let registered: RegisteredClientModule | null = null;
      const evaluator = new Function(
        "register",
        `"use strict";\n${nativeArtifact.source}`,
      ) as (registerFn: (value: RegisteredClientModule) => void) => void;
      evaluator((value) => {
        registered = value;
      });

      expect(registered).not.toBeNull();
      if (!registered) {
        throw new Error("Native artifact did not register module");
      }
      const registeredModule: RegisteredClientModule = registered;
      expect(registeredModule.id).toBe("antigravity");
      expect(typeof registeredModule.factory).toBe("function");

      const nativeUiMock = createNativePluginUiMock();
      const exportsValue = registeredModule.factory((specifier) => {
        if (specifier === "react") {
          return localRequire("react");
        }
        if (specifier === "react/jsx-runtime") {
          return localRequire("react/jsx-runtime");
        }
        if (specifier === "@liyanlabs/plugin-ui") {
          return nativeUiMock;
        }
        throw new Error(`Unexpected external import: ${specifier}`);
      });
      expect(typeof exportsValue.apply).toBe("function");

      vi.useFakeTimers();

      const registeredProviders: Array<ResourceProvider<OverviewSnapshot>> = [];
      const moduleController = new AbortController();
      const toolCalls: ClientModuleToolCall[] = [];
      let callIndex = 0;

      const ctx = {
        signal: moduleController.signal,
        sidebarRightTabs: {
          register: () => () => {},
        },
        settings: {
          register: () => async () => {},
        },
        resources: {
          register: (provider: ResourceProvider<OverviewSnapshot>) => {
            registeredProviders.push(provider);
            return async () => {};
          },
          source: () => ({
            getSnapshot: () => ({
              status: "none",
              value: undefined,
              failure: undefined,
            }),
            subscribe: () => () => {},
          }),
          pin: () => () => {},
        },
        effect: () => async () => {},
        tools: {
          call: async (
            input: ClientModuleToolCall,
          ): Promise<ClientModuleToolResult> => {
            toolCalls.push(input);
            callIndex += 1;
            if (callIndex === 1) {
              return makeOverviewToolResult(3);
            }
            if (callIndex === 2) {
              throw new Error("daemon temporarily offline");
            }
            return makeOverviewToolResult(7);
          },
        },
      };

      exportsValue.apply(ctx, {});

      expect(registeredProviders).toHaveLength(1);
      const provider = registeredProviders[0];
      expect(provider?.protocol).toBe("antigravity");
      if (!provider) {
        throw new Error("Expected antigravity resource provider");
      }

      const streamController = new AbortController();
      const iterable = provider.open(
        "liyanlabs-resource://antigravity/overview?refresh=0",
        { signal: streamController.signal },
      );
      const iterator = iterable[Symbol.asyncIterator]();

      const firstResult = await iterator.next();
      expect(firstResult.done).toBe(false);
      const firstFrame = firstResult.value as ResourceFrame<OverviewSnapshot>;
      expect(firstFrame.ok).toBe(true);
      if (firstFrame.ok) {
        expect(firstFrame.value.overview.connected).toBe(true);
        expect(firstFrame.value.overview.homes[0]?.threadCount).toBe(3);
        expect(typeof firstFrame.value.receivedAt).toBe("number");
      }

      const secondPending = iterator.next();
      await vi.advanceTimersByTimeAsync(resourcePollIntervalMs);
      const secondResult = await secondPending;
      expect(secondResult.done).toBe(false);
      const secondFrame = secondResult.value as ResourceFrame<OverviewSnapshot>;
      expect(secondFrame.ok).toBe(false);
      if (!secondFrame.ok) {
        expect(secondFrame.error).toBeInstanceOf(Error);
        expect((secondFrame.error as Error).message).toBe(
          "daemon temporarily offline",
        );
      }

      const thirdPending = iterator.next();
      await vi.advanceTimersByTimeAsync(resourcePollIntervalMs);
      const thirdResult = await thirdPending;
      expect(thirdResult.done).toBe(false);
      const thirdFrame = thirdResult.value as ResourceFrame<OverviewSnapshot>;
      expect(thirdFrame.ok).toBe(true);
      if (thirdFrame.ok) {
        expect(thirdFrame.value.overview.homes[0]?.threadCount).toBe(7);
      }

      const fourthPending = iterator.next();
      await vi.advanceTimersByTimeAsync(0);
      expect(vi.getTimerCount()).toBe(1);

      streamController.abort();
      const finalResult = await fourthPending;
      expect(finalResult).toEqual({ done: true, value: undefined });
      expect(vi.getTimerCount()).toBe(0);
      expect(toolCalls).toHaveLength(3);
      expect(
        toolCalls.every(
          (entry) =>
            entry.capabilityKey === "antigravity" &&
            entry.toolName === "antigravity.overview",
        ),
      ).toBe(true);

      moduleController.abort();
    },
    20_000,
  );
});
