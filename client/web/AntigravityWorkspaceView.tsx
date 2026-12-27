import { useEffect, useRef, useState } from "react";
import { useIsDarkMode, useTranslation } from "@liyanlabs/plugin-ui";
import { useAntigravityWorkspace } from "../shared/hooks";
import type {
  AntigravityClientContext,
  CapsuleExtensionProps,
} from "../shared/hostTypes";
import {
  billingModeLabel,
  folderBaseName,
  formatPercent,
  formatPlanBadge,
  formatRelativeTime,
  homeKindLabel,
  labels,
} from "../shared/translations";
import { AntigravityHubView } from "./AntigravityHubView";
import { ConversationPane } from "./ConversationPane";
import { UsagePopoverContent } from "./UsageSummary";

type HeaderPopover = "home" | "switcher" | "quota" | null;

export interface AntigravityWorkspaceViewProps extends CapsuleExtensionProps {
  context: AntigravityClientContext;
}

export function AntigravityWorkspaceView({
  context,
  address,
  visible,
  onAddressChange,
}: AntigravityWorkspaceViewProps) {
  const { i18n } = useTranslation();
  const isDark = useIsDarkMode();
  const copy = labels(i18n.resolvedLanguage);
  const model = useAntigravityWorkspace(context, {
    address,
    visible,
    onAddressChange,
  });
  const [openPopover, setOpenPopover] = useState<HeaderPopover>(null);
  const headerRef = useRef<HTMLElement | null>(null);

  const activeThreadSummary =
    model.conversation.threadRead?.thread ??
    model.threadsList.threads.find(
      (entry) => entry.id === model.selectedThreadId,
    );
  const inThread = Boolean(model.selectedThreadId);
  const overviewLoaded = Boolean(model.overview.value);

  useEffect(() => {
    if (!openPopover) return;
    const onPointerDown = (event: MouseEvent) => {
      if (
        headerRef.current &&
        !headerRef.current.contains(event.target as Node)
      ) {
        setOpenPopover(null);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpenPopover(null);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [openPopover]);

  const openThread = (threadId: string) => {
    setOpenPopover(null);
    model.selectThread(threadId);
  };

  const goBackToHub = () => {
    setOpenPopover(null);
    model.selectThread(null);
  };

  const account = model.accountStatus;
  const planDisplay = account ? formatPlanBadge(copy, account) : null;
  const activeBuckets =
    account && account.quotaAvailable
      ? account.buckets.filter((bucket) => !bucket.disabled)
      : [];
  const firstBucket = activeBuckets[0];
  const firstBucketUsed =
    firstBucket?.usedPercent !== undefined
      ? firstBucket.usedPercent
      : firstBucket?.remainingFraction !== undefined
        ? (1 - firstBucket.remainingFraction) * 100
        : undefined;

  const threadLocation =
    activeThreadSummary?.projectName ||
    (activeThreadSummary?.workspace
      ? folderBaseName(activeThreadSummary.workspace)
      : "");

  return (
    <section
      className="ag-plugin-root"
      data-theme={isDark ? "dark" : "light"}
      aria-label={copy.title}
    >
      <header className="ag-plugin-topbar" ref={headerRef}>
        <div className="ag-plugin-topbar-left">
          {inThread ? (
            <>
              <button
                type="button"
                className="ag-plugin-quiet-btn"
                onClick={goBackToHub}
              >
                <svg
                  width="14"
                  height="14"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  aria-hidden
                >
                  <path
                    d="M10 3.5L5.5 8 10 12.5"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
                <span>{copy.allThreads}</span>
              </button>
              <span className="ag-plugin-divider-v" />
              <button
                type="button"
                className="ag-plugin-quiet-btn"
                data-open={openPopover === "switcher" ? "true" : "false"}
                aria-label={copy.switchThread}
                aria-expanded={openPopover === "switcher"}
                style={{ maxWidth: 460 }}
                onClick={() =>
                  setOpenPopover((current) =>
                    current === "switcher" ? null : "switcher",
                  )
                }
              >
                <span className="ag-plugin-title">
                  {activeThreadSummary?.title || copy.untitledThread}
                </span>
                {threadLocation ? (
                  <span className="ag-plugin-muted" style={{ fontSize: 12 }}>
                    {threadLocation}
                  </span>
                ) : null}
                <svg
                  width="11"
                  height="11"
                  viewBox="0 0 12 12"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.5"
                  style={{ flexShrink: 0 }}
                  aria-hidden
                >
                  <path
                    d="M3 4.5l3 3 3-3"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                  />
                </svg>
              </button>
            </>
          ) : (
            <>
              <h2 className="ag-plugin-title">{copy.title}</h2>
              {model.homes.length > 0 ? (
                <>
                  <span className="ag-plugin-divider-v" />
                  <div style={{ position: "relative" }}>
                    <button
                      type="button"
                      className="ag-plugin-quiet-btn"
                      data-open={openPopover === "home" ? "true" : "false"}
                      aria-label={copy.home}
                      aria-expanded={openPopover === "home"}
                      onClick={() =>
                        setOpenPopover((current) =>
                          current === "home" ? null : "home",
                        )
                      }
                    >
                      <span>{model.activeHome?.label ?? copy.chooseHome}</span>
                      <svg
                        width="11"
                        height="11"
                        viewBox="0 0 12 12"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="1.5"
                        aria-hidden
                      >
                        <path
                          d="M3 4.5l3 3 3-3"
                          strokeLinecap="round"
                          strokeLinejoin="round"
                        />
                      </svg>
                    </button>
                    {openPopover === "home" ? (
                      <div
                        className="ag-plugin-popover ag-plugin-menu-popover"
                        role="menu"
                        style={{ top: 34, left: 0, width: 228 }}
                      >
                        {model.homes.map((home) => (
                          <button
                            key={home.homeId}
                            type="button"
                            role="menuitem"
                            className="ag-plugin-menu-item"
                            onClick={() => {
                              model.selectHome(home.homeId);
                              setOpenPopover(null);
                            }}
                          >
                            <span>
                              {home.label} · {homeKindLabel(copy, home.kind)}
                            </span>
                            <span>
                              {home.homeId === model.activeHomeId ? "✓" : ""}
                            </span>
                          </button>
                        ))}
                      </div>
                    ) : null}
                  </div>
                </>
              ) : null}
            </>
          )}
        </div>

        <div className="ag-plugin-topbar-right">
          {inThread && account ? (
            <button
              type="button"
              className="ag-plugin-quota-pill"
              data-open={openPopover === "quota" ? "true" : "false"}
              aria-label={copy.usage}
              aria-expanded={openPopover === "quota"}
              onClick={() =>
                setOpenPopover((current) =>
                  current === "quota" ? null : "quota",
                )
              }
            >
              <span
                className="ag-plugin-dot"
                data-tone={
                  !account.daemonRunning
                    ? "muted"
                    : account.account.hasValidAuth
                      ? "ok"
                      : "warn"
                }
              />
              {planDisplay ? <strong>{planDisplay}</strong> : null}
              {firstBucketUsed !== undefined ? (
                <span>{formatPercent(firstBucketUsed)}</span>
              ) : account.billingMode !== "unknown" ? (
                <span>{billingModeLabel(copy, account.billingMode)}</span>
              ) : null}
            </button>
          ) : null}

          <button
            type="button"
            className="ag-plugin-icon-btn"
            aria-label={copy.refresh}
            title={copy.refresh}
            disabled={model.isRefreshing}
            onClick={model.refreshAll}
          >
            <svg
              width="14"
              height="14"
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.5"
              className={model.isRefreshing ? "ag-plugin-spin" : undefined}
              aria-hidden
            >
              <path
                d="M13.2 8a5.2 5.2 0 1 1-1.3-3.4M13.2 2.8v2.6h-2.6"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </button>
        </div>

        {openPopover === "switcher" ? (
          <div
            className="ag-plugin-popover ag-plugin-switcher-popover"
            role="menu"
            aria-label={copy.switchThread}
          >
            <div className="ag-plugin-switcher-label">{copy.switchThread}</div>
            {model.threadsList.threads.map((thread) => (
              <button
                key={thread.id}
                type="button"
                role="menuitem"
                className="ag-plugin-switcher-item"
                data-active={
                  thread.id === model.selectedThreadId ? "true" : "false"
                }
                onClick={() => openThread(thread.id)}
              >
                <span className="ag-plugin-switcher-title">
                  {thread.title || copy.untitledThread}
                </span>
                <span className="ag-plugin-switcher-sub">
                  {[
                    thread.projectName ||
                      (thread.workspace
                        ? folderBaseName(thread.workspace)
                        : null),
                    formatRelativeTime(copy, thread.updatedAt),
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              </button>
            ))}
          </div>
        ) : null}

        {openPopover === "quota" ? (
          <div
            className="ag-plugin-popover ag-plugin-quota-popover"
            role="dialog"
            aria-label={copy.usage}
          >
            <UsagePopoverContent model={model} copy={copy} />
          </div>
        ) : null}
      </header>

      {model.overviewError ? (
        <div className="ag-plugin-banner" data-tone="error" role="alert">
          {model.overviewError || copy.overviewFailed}
        </div>
      ) : null}
      {overviewLoaded && !model.daemonRunning ? (
        <div className="ag-plugin-banner" data-tone="warn" role="status">
          {copy.offlineBanner}
        </div>
      ) : null}
      {model.actionError ? (
        <div className="ag-plugin-banner" data-tone="error" role="alert">
          {model.actionError}
        </div>
      ) : null}

      {inThread ? (
        <ConversationPane model={model} copy={copy} />
      ) : (
        <AntigravityHubView
          model={model}
          copy={copy}
          onSelectThread={openThread}
        />
      )}
    </section>
  );
}
