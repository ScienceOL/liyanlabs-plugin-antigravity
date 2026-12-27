import { useState } from "react";
import {
  Button,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
  useTranslation,
} from "@liyanlabs/plugin-ui";
import type { OverviewSnapshot } from "../shared/contract";
import type { AntigravityClientContext } from "../shared/hostTypes";
import { overviewResourceAddress } from "../shared/resources";
import { homeKindLabel, labels } from "../shared/translations";
import { useStickyResource } from "../shared/useAntigravityResources";

export interface AntigravitySettingsNativeProps {
  context: AntigravityClientContext;
}

export function AntigravitySettingsView({
  context,
}: AntigravitySettingsNativeProps) {
  const { colors } = useThemeColors();
  const { i18n } = useTranslation();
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

  const settingsSummary = [
    userSettings?.autoExecutionPolicy
      ? `auto: ${userSettings.autoExecutionPolicy}`
      : null,
    userSettings?.permissionPreset
      ? `preset: ${userSettings.permissionPreset}`
      : null,
    userSettings?.enableTerminalSandbox !== undefined
      ? `sandbox: ${userSettings.enableTerminalSandbox ? "on" : "off"}`
      : null,
    userSettings?.gcpRegion ?? null,
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <View style={styles.root} testID="antigravity-native-settings">
      <View style={styles.headerRow}>
        <View style={styles.headerText}>
          <Text style={[typography.bodySemibold, { color: colors.text }]}>
            {copy.settingsTitle}
          </Text>
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.settingsSubtitle}
          </Text>
        </View>
        <Button
          size="sm"
          variant="ghost"
          fullWidth={false}
          loading={overviewResource.status === "loading"}
          onPress={() => setRefreshTick((tick) => tick + 1)}
        >
          {copy.refresh}
        </Button>
      </View>

      {failureMessage ? (
        <Text
          accessibilityRole="alert"
          style={[typography.caption, { color: colors.error }]}
        >
          {failureMessage || copy.overviewFailed}
        </Text>
      ) : null}

      <View
        style={[
          styles.card,
          {
            backgroundColor: colors.surfaceRaised,
            borderColor: colors.separator,
          },
        ]}
      >
        <Text style={[typography.captionMedium, { color: colors.text }]}>
          {copy.settingsDaemonSection}
        </Text>
        {!overview && overviewResource.status === "loading" ? (
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.settingsChecking}
          </Text>
        ) : overview ? (
          <>
            <Text
              style={[
                typography.caption,
                { color: overview.connected ? colors.success : colors.warning },
              ]}
            >
              {overview.connected
                ? copy.settingsDaemonReady
                : copy.settingsDaemonOffline}
              {defaultHome?.lsVersion ? ` · LS v${defaultHome.lsVersion}` : ""}
            </Text>
            {!overview.connected ? (
              <Text
                style={[typography.caption, { color: colors.textSecondary }]}
              >
                {copy.settingsOfflineHint}
              </Text>
            ) : null}
          </>
        ) : (
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.settingsOfflineHint}
          </Text>
        )}
      </View>

      <View
        style={[
          styles.card,
          {
            backgroundColor: colors.surfaceRaised,
            borderColor: colors.separator,
          },
        ]}
      >
        <Text style={[typography.captionMedium, { color: colors.text }]}>
          {copy.settingsHomesSection} ({homes.length})
        </Text>
        {homes.length === 0 ? (
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.settingsHomesEmpty}
          </Text>
        ) : (
          homes.map((home) => (
            <View
              key={home.homeId}
              style={[styles.homeItem, { borderTopColor: colors.separator }]}
            >
              <Text style={[typography.captionMedium, { color: colors.text }]}>
                {home.label} · {homeKindLabel(copy, home.kind)}
                {home.homeId === defaultHomeId
                  ? ` · ${copy.settingsDefaultBadge}`
                  : ""}
              </Text>
              <Text
                style={[typography.footnote, { color: colors.textSecondary }]}
              >
                {home.daemonRunning ? copy.daemonOnline : copy.daemonOffline}
                {home.lsVersion ? ` · v${home.lsVersion}` : ""}
                {home.offlineStoreAvailable
                  ? ` · ${copy.settingsOfflineStoreReady}`
                  : ""}
                {` · ${home.threadCount} ${copy.localThreads}`}
              </Text>
              <Text
                style={[typography.footnote, { color: colors.textTertiary }]}
              >
                {home.path}
              </Text>
            </View>
          ))
        )}
      </View>

      <View
        style={[
          styles.card,
          {
            backgroundColor: colors.surfaceRaised,
            borderColor: colors.separator,
          },
        ]}
      >
        <Text style={[typography.captionMedium, { color: colors.text }]}>
          {copy.settingsProjectsSection} ({projects.length})
        </Text>
        {projects.length === 0 ? (
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {copy.settingsProjectsEmpty}
          </Text>
        ) : (
          projects.map((proj) => (
            <View
              key={proj.id}
              style={[styles.homeItem, { borderTopColor: colors.separator }]}
            >
              <Text style={[typography.captionMedium, { color: colors.text }]}>
                {proj.name}
                {proj.defaultBranch ? ` · ${proj.defaultBranch}` : ""}
              </Text>
              {proj.workspacePath ? (
                <Text
                  style={[typography.footnote, { color: colors.textTertiary }]}
                >
                  {proj.workspacePath}
                </Text>
              ) : null}
            </View>
          ))
        )}
      </View>

      {settingsSummary ? (
        <View
          style={[
            styles.card,
            {
              backgroundColor: colors.surfaceRaised,
              borderColor: colors.separator,
            },
          ]}
        >
          <Text style={[typography.captionMedium, { color: colors.text }]}>
            {copy.settingsUserConfigSection}
          </Text>
          <Text style={[typography.footnote, { color: colors.textSecondary }]}>
            {settingsSummary}
          </Text>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    padding: spacing.md,
    gap: spacing.md,
  },
  headerRow: {
    flexDirection: "row",
    justifyContent: "space-between",
    alignItems: "flex-start",
    gap: spacing.sm,
  },
  headerText: {
    flex: 1,
    gap: spacing.xs,
  },
  card: {
    borderWidth: 1,
    borderRadius: 8,
    padding: spacing.md,
    gap: spacing.xs,
  },
  homeItem: {
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingTop: spacing.xs,
    gap: 2,
  },
});
