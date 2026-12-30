import { useEffect, useMemo, useRef, useState } from "react";
import { Button, Input, Loader } from "@liyanlabs/plugin-ui";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  folderBaseName,
  shortWorkspacePath,
  type AntigravityLabels,
} from "../shared/translations";

interface ComposerBarProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
  mode: "hub" | "thread";
}

export function ComposerBar({ model, copy, mode }: ComposerBarProps) {
  const [prompt, setPrompt] = useState("");
  const [cwdDraft, setCwdDraft] = useState("");
  const [selectedProjectId, setSelectedProjectId] = useState("");
  const [selectedModel, setSelectedModel] = useState("");
  const [openMenu, setOpenMenu] = useState<"workspace" | "model" | null>(null);
  const boxRef = useRef<HTMLDivElement | null>(null);

  const modelList = model.models.data?.models ?? [];
  const defaultModelId = model.models.data?.defaultModel ?? "";
  const activeModelInfo = useMemo(
    () =>
      modelList.find(
        (entry) => entry.id === (selectedModel || defaultModelId),
      ),
    [defaultModelId, modelList, selectedModel],
  );

  const projects =
    model.threadsList.projects.length > 0
      ? model.threadsList.projects
      : (model.overview.value?.overview.projects ?? []);
  const selectedProject = useMemo(
    () => projects.find((proj) => proj.id === selectedProjectId),
    [projects, selectedProjectId],
  );

  const threadRead = model.conversation.threadRead;
  const isRunning =
    mode === "thread" &&
    (threadRead?.thread.runState === "running" ||
      threadRead?.thread.runState === "cancelling");
  const canDispatch = model.daemonRunning;

  useEffect(() => {
    if (mode === "hub" && model.threadQuery.workspace && !cwdDraft) {
      setCwdDraft(model.threadQuery.workspace);
    }
  }, [cwdDraft, mode, model.threadQuery.workspace]);

  useEffect(() => {
    if (!openMenu) return;
    const onPointerDown = (event: MouseEvent) => {
      if (boxRef.current && !boxRef.current.contains(event.target as Node)) {
        setOpenMenu(null);
      }
    };
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") setOpenMenu(null);
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [openMenu]);

  const handleSubmit = async () => {
    const trimmed = prompt.trim();
    if (!trimmed || !canDispatch) return;
    setOpenMenu(null);
    if (mode === "thread" && model.selectedThreadId && threadRead) {
      const ok = await model.conversation.sendTurn({
        threadId: threadRead.thread.id,
        prompt: trimmed,
        model: selectedModel || undefined,
      });
      if (ok) setPrompt("");
      return;
    }
    const ok = await model.conversation.startThread({
      prompt: trimmed,
      cwd: cwdDraft.trim() || undefined,
      projectId: selectedProjectId || undefined,
      model: selectedModel || undefined,
    });
    if (ok) setPrompt("");
  };

  const displayModel =
    activeModelInfo?.displayName ||
    selectedModel ||
    defaultModelId ||
    copy.defaultOption;
  const workspaceLabel = selectedProject
    ? selectedProject.name
    : cwdDraft.trim()
      ? folderBaseName(cwdDraft.trim())
      : model.threadsList.workspaces[0]
        ? folderBaseName(model.threadsList.workspaces[0])
        : copy.defaultWorkspace;

  return (
    <div className="ag-plugin-composer-box" data-mode={mode} ref={boxRef}>
      {model.conversation.error ? (
        <div role="alert" className="ag-plugin-inline-alert">
          {model.conversation.error}
        </div>
      ) : null}

      <textarea
        className="ag-plugin-composer-textarea"
        rows={2}
        value={prompt}
        onChange={(event) => setPrompt(event.target.value)}
        onKeyDown={(event) => {
          if (
            event.key === "Enter" &&
            !event.shiftKey &&
            !event.nativeEvent.isComposing
          ) {
            event.preventDefault();
            void handleSubmit();
          }
        }}
        placeholder={
          !canDispatch
            ? copy.offlineComposerPlaceholder
            : mode === "hub"
              ? copy.hubPromptPlaceholder
              : copy.threadPromptPlaceholder
        }
        aria-label={copy.send}
        disabled={!canDispatch}
      />

      <div className="ag-plugin-composer-bar">
        <div className="ag-plugin-composer-meta">
          {mode === "hub" ? (
            <button
              type="button"
              className="ag-plugin-meta-chip"
              data-open={openMenu === "workspace" ? "true" : "false"}
              aria-label={copy.workspaceDir}
              aria-expanded={openMenu === "workspace"}
              title={
                selectedProject?.workspacePath ||
                cwdDraft.trim() ||
                copy.workspaceDir
              }
              onClick={() =>
                setOpenMenu((current) =>
                  current === "workspace" ? null : "workspace",
                )
              }
            >
              <svg
                width="13"
                height="13"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.4"
                aria-hidden
              >
                <path
                  d="M2.5 4.5h4l1.2 1.3h5.8v6.2H2.5z"
                  strokeLinejoin="round"
                />
              </svg>
              <span>{workspaceLabel}</span>
            </button>
          ) : null}

          <button
            type="button"
            className="ag-plugin-meta-chip"
            data-open={openMenu === "model" ? "true" : "false"}
            aria-label={copy.composerOptions}
            aria-expanded={openMenu === "model"}
            onClick={() =>
              setOpenMenu((current) => (current === "model" ? null : "model"))
            }
          >
            <span>{displayModel}</span>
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
        </div>

        <div className="ag-plugin-send-group">
          {isRunning && threadRead ? (
            <Button
              type="button"
              size="xs"
              variant="ghost"
              disabled={!canDispatch}
              onClick={() =>
                void model.conversation.cancelTurn(threadRead.thread.id)
              }
            >
              {copy.stop}
            </Button>
          ) : null}
          <button
            type="button"
            className="ag-plugin-send-btn"
            aria-label={copy.send}
            title={copy.send}
            disabled={
              !canDispatch || model.conversation.sending || !prompt.trim()
            }
            onClick={() => void handleSubmit()}
          >
            {model.conversation.sending ? (
              <Loader size={13} aria-hidden />
            ) : (
              <svg
                width="14"
                height="14"
                viewBox="0 0 16 16"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                aria-hidden
              >
                <path
                  d="M8 12.5V3.5M4 7.5L8 3.5l4 4"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                />
              </svg>
            )}
          </button>
        </div>
      </div>

      {mode === "hub" && openMenu === "workspace" ? (
        <div
          className="ag-plugin-popover ag-plugin-options-popover"
          role="dialog"
          aria-label={copy.workspaceDir}
        >
          <div className="ag-plugin-opt-group">
            <span className="ag-plugin-opt-label">{copy.workspaceDir}</span>
            <Input
              value={cwdDraft}
              onChange={(event) => {
                setCwdDraft(event.target.value);
                setSelectedProjectId("");
              }}
              placeholder={copy.workspacePlaceholder}
              aria-label={copy.workspacePlaceholder}
            />
          </div>
          {projects.length > 0 ? (
            <div className="ag-plugin-opt-group">
              <span className="ag-plugin-opt-label">{copy.projectsLabel}</span>
              <div className="ag-plugin-opt-pills">
                {projects.slice(0, 8).map((proj) => (
                  <button
                    key={proj.id}
                    type="button"
                    className="ag-plugin-opt-pill"
                    data-selected={
                      selectedProjectId === proj.id ? "true" : "false"
                    }
                    title={proj.workspacePath || proj.name}
                    onClick={() => {
                      setSelectedProjectId(proj.id);
                      setCwdDraft(proj.workspacePath ?? "");
                      setOpenMenu(null);
                    }}
                  >
                    {proj.name}
                  </button>
                ))}
              </div>
            </div>
          ) : null}
          {model.threadsList.workspaces.length > 0 ? (
            <div className="ag-plugin-opt-group">
              <div className="ag-plugin-opt-pills">
                {model.threadsList.workspaces.slice(0, 8).map((workspace) => (
                  <button
                    key={workspace}
                    type="button"
                    className="ag-plugin-opt-pill ag-plugin-mono"
                    data-selected={
                      !selectedProjectId && cwdDraft === workspace
                        ? "true"
                        : "false"
                    }
                    title={workspace}
                    onClick={() => {
                      setSelectedProjectId("");
                      setCwdDraft(workspace);
                      setOpenMenu(null);
                    }}
                  >
                    {shortWorkspacePath(workspace)}
                  </button>
                ))}
              </div>
            </div>
          ) : null}
        </div>
      ) : null}

      {openMenu === "model" ? (
        <div
          className="ag-plugin-popover ag-plugin-options-popover"
          role="dialog"
          aria-label={copy.composerOptions}
        >
          <div className="ag-plugin-opt-group">
            <span className="ag-plugin-opt-label">{copy.modelLabel}</span>
            <div className="ag-plugin-opt-pills">
              <button
                type="button"
                className="ag-plugin-opt-pill"
                data-selected={!selectedModel ? "true" : "false"}
                onClick={() => {
                  setSelectedModel("");
                  setOpenMenu(null);
                }}
              >
                {modelList.find((entry) => entry.id === defaultModelId)?.displayName ||
                  defaultModelId ||
                  copy.defaultOption}
              </button>
              {modelList
                .filter((entry) => entry.id !== defaultModelId)
                .map((entry) => (
                  <button
                    key={entry.id}
                    type="button"
                    className="ag-plugin-opt-pill"
                    data-selected={selectedModel === entry.id ? "true" : "false"}
                    title={entry.description || entry.displayName}
                    onClick={() => {
                      setSelectedModel(entry.id);
                      setOpenMenu(null);
                    }}
                  >
                    {entry.displayName}
                  </button>
                ))}
            </div>
          </div>
        </div>
      ) : null}
    </div>
  );
}
