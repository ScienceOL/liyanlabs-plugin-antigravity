import { useEffect, useState } from "react";
import { Button, Input, Loader } from "@liyanlabs/plugin-ui";
import type { AntigravityThreadSummary } from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  formatRelativeTime,
  runStateLabel,
  type AntigravityLabels,
} from "../shared/translations";
import { ComposerBar } from "./ComposerBar";
import { UsageStatusStrip } from "./UsageSummary";

interface AntigravityHubViewProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
  onSelectThread: (threadId: string) => void;
}

function statusTone(
  state: AntigravityThreadSummary["runState"],
): "busy" | "warn" | undefined {
  if (state === "running" || state === "cancelling") return "busy";
  if (state === "waiting") return "warn";
  return undefined;
}

export function AntigravityHubView({
  model,
  copy,
  onSelectThread,
}: AntigravityHubViewProps) {
  const [menuThreadId, setMenuThreadId] = useState<string | null>(null);
  const [renamingId, setRenamingId] = useState<string | null>(null);
  const [renameDraft, setRenameDraft] = useState("");
  const [filterOpen, setFilterOpen] = useState(false);

  useEffect(() => {
    if (!menuThreadId && !filterOpen) return;
    const onPointerDown = (event: MouseEvent) => {
      const target = event.target as HTMLElement | null;
      if (!target?.closest("[data-ag-menu]")) {
        setMenuThreadId(null);
        setFilterOpen(false);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        setMenuThreadId(null);
        setFilterOpen(false);
      }
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [filterOpen, menuThreadId]);

  const startRename = (thread: AntigravityThreadSummary) => {
    setMenuThreadId(null);
    setRenamingId(thread.id);
    setRenameDraft(thread.title);
  };

  const commitRename = async (threadId: string) => {
    const trimmed = renameDraft.trim();
    if (!trimmed) return;
    const ok = await model.manageThread(threadId, "rename", trimmed);
    if (ok) {
      setRenamingId(null);
      setRenameDraft("");
    }
  };

  const projects = model.threadsList.projects;
  const workspaces = model.threadsList.workspaces;
  const hasFilterChoices = projects.length > 0 || workspaces.length > 1;
  const selectedProject = projects.find(
    (proj) => proj.id === model.threadQuery.projectId,
  );
  const filterLabel = selectedProject
    ? selectedProject.name
    : model.threadQuery.workspace
      ? folderBaseName(model.threadQuery.workspace)
      : copy.allWorkspaces;

  return (
    <main className="ag-plugin-hub" aria-label={copy.title}>
      <div className="ag-plugin-hub-inner">
        <UsageStatusStrip model={model} copy={copy} />

        <ComposerBar model={model} copy={copy} mode="hub" />

        <section
          className="ag-plugin-list-section"
          aria-label={copy.tabsThreads}
        >
          <div className="ag-plugin-list-toolbar">
            <div className="ag-plugin-seg-tabs" role="group">
              <button
                type="button"
                className="ag-plugin-seg-tab"
                aria-pressed={!model.threadQuery.archived}
                onClick={() =>
                  model.setThreadQuery((current) => ({
                    ...current,
                    archived: false,
                  }))
                }
              >
                {copy.recentThreads}
              </button>
              <button
                type="button"
                className="ag-plugin-seg-tab"
                aria-pressed={model.threadQuery.archived}
                onClick={() =>
                  model.setThreadQuery((current) => ({
                    ...current,
                    archived: true,
                  }))
                }
              >
                {copy.archivedThreads}
              </button>
            </div>

            <div className="ag-plugin-list-filters">
              {hasFilterChoices ? (
                <div style={{ position: "relative" }} data-ag-menu="filter">
                  <button
                    type="button"
                    className="ag-plugin-quiet-btn"
                    data-open={filterOpen ? "true" : "false"}
                    onClick={() => setFilterOpen((current) => !current)}
                  >
                    <span>{filterLabel}</span>
                    <svg
                      width="10"
                      height="10"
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
                  {filterOpen ? (
                    <div
                      className="ag-plugin-popover ag-plugin-menu-popover"
                      style={{ top: 32, right: 0, width: 220 }}
                    >
                      <button
                        type="button"
                        className="ag-plugin-menu-item"
                        onClick={() => {
                          model.setThreadQuery((current) => ({
                            ...current,
                            workspace: "",
                            projectId: "",
                          }));
                          setFilterOpen(false);
                        }}
                      >
                        <span>{copy.allWorkspaces}</span>
                        <span>
                          {!model.threadQuery.workspace &&
                          !model.threadQuery.projectId
                            ? "✓"
                            : ""}
                        </span>
                      </button>
                      {projects.map((proj) => (
                        <button
                          key={`proj:${proj.id}`}
                          type="button"
                          className="ag-plugin-menu-item"
                          title={proj.workspacePath || proj.name}
                          onClick={() => {
                            model.setThreadQuery((current) => ({
                              ...current,
                              projectId: proj.id,
                              workspace: "",
                            }));
                            setFilterOpen(false);
                          }}
                        >
                          <span
                            style={{
                              overflow: "hidden",
                              textOverflow: "ellipsis",
                              whiteSpace: "nowrap",
                            }}
                          >
                            {proj.name}
                          </span>
                          <span>
                            {model.threadQuery.projectId === proj.id ? "✓" : ""}
                          </span>
                        </button>
                      ))}
                      {workspaces.map((workspace) => (
                        <button
                          key={`ws:${workspace}`}
                          type="button"
                          className="ag-plugin-menu-item"
                          title={workspace}
                          onClick={() => {
                            model.setThreadQuery((current) => ({
                              ...current,
                              workspace,
                              projectId: "",
                            }));
                            setFilterOpen(false);
                          }}
                        >
                          <span
                            style={{
                              overflow: "hidden",
                              textOverflow: "ellipsis",
                              whiteSpace: "nowrap",
                            }}
                          >
                            {folderBaseName(workspace)}
                          </span>
                          <span>
                            {model.threadQuery.workspace === workspace
                              ? "✓"
                              : ""}
                          </span>
                        </button>
                      ))}
                    </div>
                  ) : null}
                </div>
              ) : null}

              <div className="ag-plugin-search-wrap">
                <svg
                  width="12"
                  height="12"
                  viewBox="0 0 16 16"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.6"
                  aria-hidden
                >
                  <circle cx="7.2" cy="7.2" r="4.6" />
                  <path d="M10.8 10.8L14 14" strokeLinecap="round" />
                </svg>
                <input
                  type="search"
                  className="ag-plugin-search-input"
                  value={model.threadQuery.search}
                  onChange={(event) =>
                    model.setThreadQuery((current) => ({
                      ...current,
                      search: event.target.value,
                    }))
                  }
                  placeholder={copy.searchPlaceholder}
                  aria-label={copy.searchPlaceholder}
                />
              </div>
            </div>
          </div>

          {model.threadsList.error ? (
            <div className="ag-plugin-inline-alert" role="alert">
              {model.threadsList.error}
            </div>
          ) : null}

          {model.threadsList.loading &&
          model.threadsList.threads.length === 0 ? (
            <div className="ag-plugin-empty-state">
              <Loader size={14} aria-hidden />{" "}
              <span>{copy.loadingThreads}</span>
            </div>
          ) : null}

          {!model.threadsList.loading &&
          model.threadsList.threads.length === 0 ? (
            <div className="ag-plugin-empty-state">{copy.noThreads}</div>
          ) : null}

          {model.threadsList.threads.length > 0 ? (
            <div className="ag-plugin-rows">
              {model.threadsList.threads.map((thread) => {
                const tone = statusTone(thread.runState);
                const relTime = formatRelativeTime(
                  copy,
                  thread.updatedAt ?? thread.createdAt,
                );
                const isMenuOpen = menuThreadId === thread.id;
                const busy = model.managingThreadId === thread.id;
                const canMutate = model.daemonRunning && !busy;
                const locationLabel =
                  thread.projectName ||
                  (thread.workspace ? folderBaseName(thread.workspace) : "");

                return (
                  <article
                    key={thread.id}
                    className="ag-plugin-row"
                    data-menu-open={isMenuOpen ? "true" : "false"}
                  >
                    {renamingId === thread.id ? (
                      <div className="ag-plugin-rename-row">
                        <Input
                          value={renameDraft}
                          onChange={(event) =>
                            setRenameDraft(event.target.value)
                          }
                          onKeyDown={(event) => {
                            if (event.key === "Enter") {
                              event.preventDefault();
                              void commitRename(thread.id);
                            }
                            if (event.key === "Escape") {
                              setRenamingId(null);
                            }
                          }}
                          placeholder={copy.renamePlaceholder}
                          aria-label={copy.renamePlaceholder}
                        />
                        <Button
                          type="button"
                          size="xs"
                          disabled={!canMutate || !renameDraft.trim()}
                          onClick={() => void commitRename(thread.id)}
                        >
                          {copy.save}
                        </Button>
                        <Button
                          type="button"
                          size="xs"
                          variant="ghost"
                          onClick={() => setRenamingId(null)}
                        >
                          {copy.cancel}
                        </Button>
                      </div>
                    ) : (
                      <>
                        <button
                          type="button"
                          className="ag-plugin-row-btn"
                          onClick={() => onSelectThread(thread.id)}
                        >
                          <div className="ag-plugin-row-body">
                            <div className="ag-plugin-row-title-line">
                              {tone ? (
                                <span
                                  className="ag-plugin-status-pill"
                                  data-tone={tone}
                                >
                                  <span
                                    className="ag-plugin-dot"
                                    data-tone={tone}
                                  />
                                  {runStateLabel(copy, thread.runState)}
                                </span>
                              ) : null}
                              {thread.pinned ? (
                                <span
                                  className="ag-plugin-chip"
                                  aria-label={copy.pin}
                                >
                                  ★
                                </span>
                              ) : null}
                              <span className="ag-plugin-row-title">
                                {thread.title || copy.untitledThread}
                              </span>
                            </div>
                            {thread.preview ? (
                              <span className="ag-plugin-row-snippet">
                                {thread.preview}
                              </span>
                            ) : null}
                          </div>

                          <div className="ag-plugin-row-right">
                            {locationLabel ? (
                              <span
                                className="ag-plugin-row-folder"
                                title={thread.workspace || locationLabel}
                              >
                                {locationLabel}
                              </span>
                            ) : null}
                            <span className="ag-plugin-row-time">
                              {relTime}
                            </span>
                          </div>
                        </button>

                        <button
                          type="button"
                          className="ag-plugin-row-more"
                          data-ag-menu="row"
                          aria-label={copy.moreActions}
                          aria-expanded={isMenuOpen}
                          onClick={(event) => {
                            event.stopPropagation();
                            setMenuThreadId((current) =>
                              current === thread.id ? null : thread.id,
                            );
                          }}
                        >
                          <svg
                            width="14"
                            height="14"
                            viewBox="0 0 16 16"
                            fill="currentColor"
                            aria-hidden
                          >
                            <circle cx="3.5" cy="8" r="1.2" />
                            <circle cx="8" cy="8" r="1.2" />
                            <circle cx="12.5" cy="8" r="1.2" />
                          </svg>
                        </button>

                        {isMenuOpen ? (
                          <div
                            className="ag-plugin-popover ag-plugin-menu-popover"
                            data-ag-menu="row"
                            role="menu"
                            style={{ top: 38, right: 10 }}
                          >
                            <button
                              type="button"
                              role="menuitem"
                              className="ag-plugin-menu-item"
                              disabled={!canMutate}
                              onClick={() => startRename(thread)}
                            >
                              {copy.rename}
                            </button>
                            <button
                              type="button"
                              role="menuitem"
                              className="ag-plugin-menu-item"
                              disabled={!canMutate}
                              onClick={() => {
                                setMenuThreadId(null);
                                void model.manageThread(
                                  thread.id,
                                  thread.pinned ? "unpin" : "pin",
                                );
                              }}
                            >
                              {thread.pinned ? copy.unpin : copy.pin}
                            </button>
                            <button
                              type="button"
                              role="menuitem"
                              className="ag-plugin-menu-item"
                              disabled={!canMutate}
                              onClick={() => {
                                setMenuThreadId(null);
                                void model.manageThread(
                                  thread.id,
                                  thread.archived ? "unarchive" : "archive",
                                );
                              }}
                            >
                              {thread.archived ? copy.unarchive : copy.archive}
                            </button>
                            <button
                              type="button"
                              role="menuitem"
                              className="ag-plugin-menu-item"
                              data-tone="danger"
                              disabled={!canMutate}
                              onClick={() => {
                                setMenuThreadId(null);
                                void model.deleteThread(thread.id);
                              }}
                            >
                              {copy.deleteAction}
                            </button>
                          </div>
                        ) : null}
                      </>
                    )}
                  </article>
                );
              })}
            </div>
          ) : null}

          {model.threadsList.nextCursor ? (
            <button
              type="button"
              className="ag-plugin-load-more"
              disabled={model.threadsList.loadingMore}
              onClick={() => void model.threadsList.loadMore()}
            >
              {model.threadsList.loadingMore ? (
                <Loader size={13} aria-hidden />
              ) : null}
              <span>{copy.loadMore}</span>
            </button>
          ) : null}
        </section>
      </div>
    </main>
  );
}
