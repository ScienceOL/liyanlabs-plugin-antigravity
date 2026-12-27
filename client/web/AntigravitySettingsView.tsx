import { useState } from "react";
import {
  StatefulButton,
  useIsDarkMode,
  useTranslation,
} from "@liyanlabs/plugin-ui";
import type { OverviewSnapshot } from "../shared/contract";
import type { AntigravityClientContext } from "../shared/hostTypes";
import { overviewResourceAddress } from "../shared/resources";
import { homeKindLabel, labels } from "../shared/translations";
import { useStickyResource } from "../shared/useAntigravityResources";

export interface AntigravitySettingsViewProps {
  context: AntigravityClientContext;
}

export function AntigravitySettingsView({
  context,
}: AntigravitySettingsViewProps) {
  const { i18n } = useTranslation();
  const isDark = useIsDarkMode();
  const copy = labels(i18n.resolvedLanguage);
  const [refreshTick, setRefreshTick] = useState(0);

  const overviewResource = useStickyResource<OverviewSnapshot>(
    context,
    overviewResourceAddress(refreshTick),
    "antigravity:settings",
  );

  const overview = overviewResource.value?.overview;
  const homes = overview?.homes ?? [];
  const projects = overview?.projects ?? [];
  const userSettings = overview?.userSettings;
  const defaultHomeId = overview?.defaultHomeId ?? "";
  const defaultHome = homes.find((home) => home.homeId === defaultHomeId);
  const failureMessage =
    overviewResource.status === "failed" && overviewResource.failure
      ? overviewResource.failure instanceof Error
        ? overviewResource.failure.message
        : String(overviewResource.failure)
      : null;

  const refreshState =
    overviewResource.status === "failed"
      ? "error"
      : overviewResource.status === "loading"
        ? "loading"
        : "idle";

  const hasUserSettings = Boolean(
    userSettings?.autoExecutionPolicy ||
      userSettings?.permissionPreset ||
      userSettings?.gcpRegion ||
      userSettings?.enableTerminalSandbox !== undefined,
  );

  return (
    <div
      className="ag-plugin-root ag-plugin-settings"
      data-theme={isDark ? "dark" : "light"}
    >
      <div className="ag-plugin-settings-head">
        <div className="ag-plugin-settings-title">
          <h3>{copy.settingsTitle}</h3>
          <p className="ag-plugin-muted">{copy.settingsSubtitle}</p>
        </div>
        <StatefulButton
          type="button"
          size="sm"
          variant="outline"
          state={refreshState}
          loadingText={copy.refreshing}
          errorText={copy.retry}
          successText={copy.refreshed}
          onClick={() => setRefreshTick((tick) => tick + 1)}
        >
          {copy.refresh}
        </StatefulButton>
      </div>

      {failureMessage ? (
        <div className="ag-plugin-banner" data-tone="error" role="alert">
          {failureMessage || copy.overviewFailed}
        </div>
      ) : null}

      <div className="ag-plugin-section">
        <div className="ag-plugin-section-head">
          <span>{copy.settingsDaemonSection}</span>
          {overview ? (
            <span
              className="ag-plugin-chip"
              data-tone={overview.connected ? "ok" : "warn"}
            >
              {overview.connected
                ? copy.settingsDaemonReady
                : copy.settingsDaemonOffline}
            </span>
          ) : null}
        </div>
        {!overview && overviewResource.status === "loading" ? (
          <p className="ag-plugin-muted">{copy.settingsChecking}</p>
        ) : overview ? (
          <div className="ag-plugin-settings-chips">
            {defaultHome?.lsVersion ? (
              <span className="ag-plugin-chip ag-plugin-mono">
                LS v{defaultHome.lsVersion}
              </span>
            ) : null}
            {defaultHome?.daemonKind ? (
              <span className="ag-plugin-chip">{defaultHome.daemonKind}</span>
            ) : null}
            {!overview.connected ? (
              <p className="ag-plugin-muted">{copy.settingsOfflineHint}</p>
            ) : null}
          </div>
        ) : null}
      </div>

      <div className="ag-plugin-section">
        <div className="ag-plugin-section-head">
          <span>{copy.settingsHomesSection}</span>
          <span className="ag-plugin-chip">{homes.length}</span>
        </div>
        {homes.length === 0 ? (
          <p className="ag-plugin-muted">{copy.settingsHomesEmpty}</p>
        ) : (
          <div className="ag-plugin-settings-homes">
            {homes.map((home) => (
              <div key={home.homeId} className="ag-plugin-settings-home">
                <div className="ag-plugin-settings-home-row">
                  <strong>{home.label}</strong>
                  {home.homeId === defaultHomeId ? (
                    <span className="ag-plugin-chip" data-tone="ok">
                      {copy.settingsDefaultBadge}
                    </span>
                  ) : null}
                  <span className="ag-plugin-chip">
                    {homeKindLabel(copy, home.kind)}
                  </span>
                  {home.distro ? (
                    <span className="ag-plugin-chip ag-plugin-mono">
                      {home.distro}
                    </span>
                  ) : null}
                  <span
                    className="ag-plugin-chip"
                    data-tone={home.daemonRunning ? "ok" : "warn"}
                  >
                    {home.daemonRunning
                      ? copy.daemonOnline
                      : copy.daemonOffline}
                  </span>
                  {home.offlineStoreAvailable ? (
                    <span className="ag-plugin-chip">
                      {copy.settingsOfflineStoreReady}
                    </span>
                  ) : null}
                </div>
                <div className="ag-plugin-settings-home-meta ag-plugin-muted">
                  <span className="ag-plugin-mono">{home.path}</span>
                  {home.lsVersion ? (
                    <span className="ag-plugin-mono">v{home.lsVersion}</span>
                  ) : null}
                  <span>
                    {home.threadCount} {copy.localThreads}
                  </span>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <div className="ag-plugin-section">
        <div className="ag-plugin-section-head">
          <span>{copy.settingsProjectsSection}</span>
          <span className="ag-plugin-chip">{projects.length}</span>
        </div>
        {projects.length === 0 ? (
          <p className="ag-plugin-muted">{copy.settingsProjectsEmpty}</p>
        ) : (
          <div className="ag-plugin-settings-homes">
            {projects.map((proj) => (
              <div key={proj.id} className="ag-plugin-settings-home">
                <div className="ag-plugin-settings-home-row">
                  <strong>{proj.name}</strong>
                  {proj.defaultBranch ? (
                    <span className="ag-plugin-chip ag-plugin-mono">
                      {proj.defaultBranch}
                    </span>
                  ) : null}
                </div>
                {proj.workspacePath ? (
                  <div className="ag-plugin-settings-home-meta ag-plugin-muted">
                    <span className="ag-plugin-mono">{proj.workspacePath}</span>
                  </div>
                ) : null}
              </div>
            ))}
          </div>
        )}
      </div>

      {hasUserSettings && userSettings ? (
        <div className="ag-plugin-section">
          <div className="ag-plugin-section-head">
            <span>{copy.settingsUserConfigSection}</span>
          </div>
          <div className="ag-plugin-settings-chips">
            {userSettings.autoExecutionPolicy ? (
              <span className="ag-plugin-chip ag-plugin-mono">
                auto: {userSettings.autoExecutionPolicy}
              </span>
            ) : null}
            {userSettings.permissionPreset ? (
              <span className="ag-plugin-chip ag-plugin-mono">
                preset: {userSettings.permissionPreset}
              </span>
            ) : null}
            {userSettings.enableTerminalSandbox !== undefined ? (
              <span className="ag-plugin-chip">
                sandbox: {userSettings.enableTerminalSandbox ? "on" : "off"}
              </span>
            ) : null}
            {userSettings.gcpRegion ? (
              <span className="ag-plugin-chip ag-plugin-mono">
                {userSettings.gcpRegion}
              </span>
            ) : null}
          </div>
        </div>
      ) : null}
    </div>
  );
}
