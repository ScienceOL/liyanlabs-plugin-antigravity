import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  capabilityKey,
  decodeThreadManage,
  type AccountSnapshot,
  type AntigravityAccountStatus,
  type OverviewSnapshot,
} from "./contract";
import {
  isConfirmationCancelled,
  type AntigravityClientContext,
} from "./hostTypes";
import {
  parseAntigravityAddress,
  threadAddress,
  workspaceAddress,
} from "./panel";
import { accountResourceAddress, overviewResourceAddress } from "./resources";
import { useAntigravityConversation } from "./useAntigravityConversation";
import {
  invokeAntigravityAction,
  linkAbortSignal,
  useModelsList,
  useStickyResource,
  useThreadsList,
  type ThreadsQueryState,
} from "./useAntigravityResources";

export type {
  RespondApprovalInput,
  SendTurnInput,
  StartThreadInput,
} from "./useAntigravityConversation";

export interface AntigravityWorkspaceHookOptions {
  address?: string;
  visible?: boolean;
  onAddressChange?: (address: string) => void;
}

export function useAntigravityWorkspace(
  ctx: AntigravityClientContext,
  options: AntigravityWorkspaceHookOptions = {},
) {
  const { address, visible: visibleProp, onAddressChange } = options;
  const visible = visibleProp !== false;
  const parsedAddress = useMemo(
    () => parseAntigravityAddress(address),
    [address],
  );

  const [refreshTick, setRefreshTick] = useState(0);
  const [accountForceRefresh, setAccountForceRefresh] = useState(false);
  const [threadsRefreshTick, setThreadsRefreshTick] = useState(0);
  const [selectedHomeId, setSelectedHomeId] = useState(
    parsedAddress?.kind === "thread" ? (parsedAddress.homeId ?? "") : "",
  );
  const [selectedThreadId, setSelectedThreadId] = useState<string | null>(
    parsedAddress?.kind === "thread" ? (parsedAddress.threadId ?? null) : null,
  );
  const [threadQuery, setThreadQuery] = useState<ThreadsQueryState>({
    search: "",
    archived: false,
    workspace: "",
    projectId: "",
  });
  const [actionError, setActionError] = useState<string | null>(null);
  const [managingThreadId, setManagingThreadId] = useState<string | null>(null);

  const actionControllerRef = useRef<AbortController | null>(null);

  useEffect(() => {
    if (parsedAddress?.kind === "thread" && parsedAddress.threadId) {
      if (parsedAddress.homeId) setSelectedHomeId(parsedAddress.homeId);
      setSelectedThreadId(parsedAddress.threadId);
    }
  }, [parsedAddress]);

  const available = true;
  const scopeKey = "antigravity";

  useEffect(() => {
    const controller = new AbortController();
    actionControllerRef.current = controller;
    const unlink = linkAbortSignal(ctx.signal, controller);
    setActionError(null);
    return () => {
      controller.abort();
      if (actionControllerRef.current === controller) {
        actionControllerRef.current = null;
      }
      unlink();
    };
  }, [ctx]);

  const overview = useStickyResource<OverviewSnapshot>(
    ctx,
    visible ? overviewResourceAddress(refreshTick) : null,
    scopeKey,
  );

  const overviewError = useMemo(() => {
    if (overview.status !== "failed" || !overview.failure) return null;
    return overview.failure instanceof Error
      ? overview.failure.message
      : String(overview.failure);
  }, [overview.failure, overview.status]);

  const homes = overview.value?.overview.homes ?? [];
  const activeHomeId = useMemo(() => {
    if (
      selectedHomeId &&
      (homes.length === 0 ||
        homes.some((home) => home.homeId === selectedHomeId))
    ) {
      return selectedHomeId;
    }
    return overview.value?.overview.defaultHomeId ?? homes[0]?.homeId ?? "";
  }, [homes, overview.value?.overview.defaultHomeId, selectedHomeId]);

  const activeHome = useMemo(
    () => homes.find((home) => home.homeId === activeHomeId),
    [activeHomeId, homes],
  );
  const daemonRunning = Boolean(
    activeHome?.daemonRunning ?? overview.value?.overview.connected,
  );

  const accountScopeKey = `${scopeKey}:${activeHomeId}`;
  const accountResource = useStickyResource<AccountSnapshot>(
    ctx,
    visible && activeHomeId
      ? accountResourceAddress(activeHomeId, refreshTick, accountForceRefresh)
      : null,
    accountScopeKey,
  );

  const accountStatus: AntigravityAccountStatus | undefined =
    accountResource.value?.account;

  const models = useModelsList(ctx, available, activeHomeId, refreshTick);

  const threadsList = useThreadsList(
    ctx,
    available,
    activeHomeId,
    threadQuery,
    refreshTick + threadsRefreshTick,
  );

  const handleThreadStarted = useCallback(
    (threadId: string) => {
      setSelectedThreadId(threadId);
      setThreadsRefreshTick((tick) => tick + 1);
      if (activeHomeId) {
        onAddressChange?.(threadAddress(activeHomeId, threadId));
      }
    },
    [activeHomeId, onAddressChange],
  );

  const handleTurnFinished = useCallback(() => {
    setThreadsRefreshTick((tick) => tick + 1);
    setRefreshTick((tick) => tick + 1);
  }, []);

  const conversation = useAntigravityConversation({
    ctx,
    available,
    homeId: activeHomeId,
    selectedThreadId,
    visible,
    refreshTick,
    onThreadStarted: handleThreadStarted,
    onTurnFinished: handleTurnFinished,
  });

  const selectHome = useCallback(
    (nextHomeId: string) => {
      setSelectedHomeId(nextHomeId);
      setSelectedThreadId(null);
      setAccountForceRefresh(false);
      setThreadQuery((current) => ({ ...current, workspace: "", projectId: "" }));
      onAddressChange?.(workspaceAddress);
    },
    [onAddressChange],
  );

  const selectThread = useCallback(
    (threadId: string | null) => {
      setSelectedThreadId(threadId);
      if (threadId && activeHomeId) {
        onAddressChange?.(threadAddress(activeHomeId, threadId));
      } else {
        onAddressChange?.(workspaceAddress);
      }
    },
    [activeHomeId, onAddressChange],
  );

  const refreshAll = useCallback(() => {
    setActionError(null);
    setAccountForceRefresh(true);
    setRefreshTick((tick) => tick + 1);
  }, []);

  const manageThread = useCallback(
    async (
      threadId: string,
      action: "rename" | "archive" | "unarchive" | "pin" | "unpin",
      title?: string,
    ): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setManagingThreadId(threadId);
      setActionError(null);
      const args: Record<string, unknown> = { threadId, action };
      if (activeHomeId) args.homeId = activeHomeId;
      if (title !== undefined) args.title = title;
      try {
        const reply = await invokeAntigravityAction(
          ctx,
          {
            capabilityKey,
            toolName: "antigravity.thread.manage",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        decodeThreadManage(reply);
        setThreadsRefreshTick((tick) => tick + 1);
        if (selectedThreadId === threadId) {
          setRefreshTick((tick) => tick + 1);
        }
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setActionError(
            caught instanceof Error ? caught.message : String(caught),
          );
        }
        return false;
      } finally {
        setManagingThreadId(null);
      }
    },
    [activeHomeId, available, ctx, selectedThreadId],
  );

  const deleteThread = useCallback(
    async (threadId: string): Promise<boolean> => {
      const controller = actionControllerRef.current;
      if (!available || !controller) return false;
      setManagingThreadId(threadId);
      setActionError(null);
      const args: Record<string, unknown> = { threadId };
      if (activeHomeId) args.homeId = activeHomeId;
      try {
        await invokeAntigravityAction(
          ctx,
          {
            capabilityKey,
            toolName: "antigravity.thread.delete",
            arguments: args,
          },
          controller.signal,
        );
        if (controller.signal.aborted) return false;
        if (selectedThreadId === threadId) {
          selectThread(null);
        }
        setThreadsRefreshTick((tick) => tick + 1);
        return true;
      } catch (caught) {
        if (!controller.signal.aborted && !isConfirmationCancelled(caught)) {
          setActionError(
            caught instanceof Error ? caught.message : String(caught),
          );
        }
        return false;
      } finally {
        setManagingThreadId(null);
      }
    },
    [activeHomeId, available, ctx, selectThread, selectedThreadId],
  );

  const isRefreshing =
    overview.status === "loading" ||
    accountResource.status === "loading" ||
    threadsList.loading;

  return {
    available,
    daemonRunning,
    overview,
    overviewError,
    homes,
    activeHomeId,
    activeHome,
    selectHome,
    accountResource,
    accountStatus,
    models,
    threadsList,
    threadQuery,
    setThreadQuery,
    selectedThreadId,
    selectThread,
    conversation,
    managingThreadId,
    manageThread,
    deleteThread,
    actionError,
    isRefreshing,
    refreshAll,
  };
}

export type AntigravityWorkspaceModel = ReturnType<
  typeof useAntigravityWorkspace
>;
