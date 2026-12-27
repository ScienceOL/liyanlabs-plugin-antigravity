import { useState } from "react";
import {
  Pressable,
  ProgressBar,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
} from "@liyanlabs/plugin-ui";
import type {
  AntigravityCreditsInfo,
  AntigravityQuotaBucket,
} from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  billingModeLabel,
  formatPercent,
  formatPlanBadge,
  formatTokens,
  type AntigravityLabels,
} from "../shared/translations";

interface UsageSummaryNativeProps {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
  defaultExpanded?: boolean;
}

function resolveUsedPercent(bucket: AntigravityQuotaBucket): number | null {
  if (bucket.usedPercent !== undefined && Number.isFinite(bucket.usedPercent)) {
    return Math.min(100, Math.max(0, bucket.usedPercent));
  }
  if (
    bucket.remainingFraction !== undefined &&
    Number.isFinite(bucket.remainingFraction)
  ) {
    return Math.min(100, Math.max(0, (1 - bucket.remainingFraction) * 100));
  }
  return null;
}

function formatCreditValue(info?: AntigravityCreditsInfo): string | null {
  if (!info) return null;
  if (info.available !== undefined && info.monthly !== undefined) {
    return `${info.available.toLocaleString()} / ${info.monthly.toLocaleString()}`;
  }
  if (info.available !== undefined) return info.available.toLocaleString();
  if (info.monthly !== undefined) return info.monthly.toLocaleString();
  return null;
}

function QuotaMeterNative({
  bucket,
  copy,
}: {
  bucket: AntigravityQuotaBucket;
  copy: AntigravityLabels;
}) {
  const { colors } = useThemeColors();
  const label = [bucket.displayName, bucket.window].filter(Boolean).join(" · ");
  const used = resolveUsedPercent(bucket);

  if (used === null) {
    return (
      <View style={styles.meter}>
        <View style={styles.between}>
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {label}
          </Text>
          <Text style={[typography.captionMedium, { color: colors.text }]}>
            {bucket.remainingAmount ?? "—"}
          </Text>
        </View>
      </View>
    );
  }

  return (
    <View style={styles.meter}>
      <View style={styles.between}>
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {label}
        </Text>
        <Text style={[typography.captionMedium, { color: colors.text }]}>
          {formatPercent(used)} {copy.usedSuffix}
        </Text>
      </View>
      <ProgressBar
        value={used}
        tone={used >= 75 ? "accent" : "neutral"}
        thickness="hairline"
        accessibilityLabel={label}
      />
      {bucket.resetTime ? (
        <Text style={[typography.footnote, { color: colors.textTertiary }]}>
          {copy.resetsAt} {bucket.resetTime}
        </Text>
      ) : null}
    </View>
  );
}

export function UsageSummaryNative({
  model,
  copy,
  defaultExpanded = false,
}: UsageSummaryNativeProps) {
  const { colors } = useThemeColors();
  const [expanded, setExpanded] = useState(defaultExpanded);
  const account = model.accountStatus;

  if (model.accountResource.status === "loading" && !account) {
    return (
      <View
        style={[
          styles.strip,
          {
            backgroundColor: colors.surfaceRaised,
            borderColor: colors.separator,
          },
        ]}
      >
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {copy.loadingUsage}
        </Text>
      </View>
    );
  }

  if (!account) return null;

  const activeBuckets = account.quotaAvailable
    ? account.buckets.filter((bucket) => !bucket.disabled)
    : [];
  const promptVal = formatCreditValue(account.promptCredits);
  const flowVal = formatCreditValue(account.flowCredits);
  const dailyBuckets = account.localStats.daily.slice(-14);
  const peakBucket = dailyBuckets.reduce(
    (highest, bucket) => Math.max(highest, bucket.tokens),
    0,
  );
  const denom = Math.max(peakBucket, 1);
  const dotColor = !account.daemonRunning
    ? colors.textTertiary
    : account.account.hasValidAuth
      ? colors.success
      : colors.warning;

  const metaLine = [
    account.account.email || account.account.name,
    account.account.projectId,
    account.daemonRunning ? copy.daemonOnline : copy.daemonOffline,
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <View
      style={[
        styles.strip,
        {
          backgroundColor: colors.surfaceRaised,
          borderColor: colors.separator,
        },
      ]}
    >
      <View style={styles.between}>
        <View style={styles.planBlock}>
          <View style={styles.planRow}>
            <View style={[styles.dot, { backgroundColor: dotColor }]} />
            <Text style={[typography.bodySemibold, { color: colors.text }]}>
              {formatPlanBadge(copy, account)}
            </Text>
          </View>
          {metaLine ? (
            <Text
              numberOfLines={1}
              style={[typography.footnote, { color: colors.textTertiary }]}
            >
              {metaLine}
            </Text>
          ) : null}
        </View>

        <Pressable
          accessibilityRole="button"
          onPress={() => setExpanded((current) => !current)}
          style={styles.toggleBtn}
        >
          <Text style={[typography.caption, { color: colors.textSecondary }]}>
            {expanded ? `${copy.hideTrends} ▴` : `${copy.usageTrends} ▾`}
          </Text>
        </Pressable>
      </View>

      {activeBuckets.length > 0 ? (
        <View style={styles.metersCol}>
          {activeBuckets.slice(0, 4).map((bucket) => (
            <QuotaMeterNative
              key={bucket.bucketId}
              bucket={bucket}
              copy={copy}
            />
          ))}
        </View>
      ) : account.billingMode === "gcp_paygo" ? (
        <Text style={[typography.footnote, { color: colors.textTertiary }]}>
          {copy.paygoNoBucketNote}
        </Text>
      ) : null}

      {promptVal ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {copy.promptCredits}: {promptVal}
        </Text>
      ) : null}
      {flowVal ? (
        <Text style={[typography.caption, { color: colors.textSecondary }]}>
          {copy.flowCredits}: {flowVal}
        </Text>
      ) : null}

      {expanded ? (
        <View
          style={[styles.extraSection, { borderTopColor: colors.separator }]}
        >
          <View style={styles.smallGap}>
            <Text
              style={[typography.captionMedium, { color: colors.textSecondary }]}
            >
              {copy.recent14Days}
            </Text>
            <Text
              style={[typography.footnote, { color: colors.textTertiary }]}
            >
              {account.localStats.totalThreads} {copy.localThreads} ·{" "}
              {formatTokens(account.localStats.totalTokens)} {copy.tokensLabel}
              {account.localStats.peakDayTokens > 0
                ? ` · ${copy.peakDaily} ${formatTokens(account.localStats.peakDayTokens)}`
                : ""}
            </Text>
          </View>

          {dailyBuckets.length > 0 ? (
            <View style={styles.barsRow}>
              {dailyBuckets.map((bucket) => (
                <View
                  key={bucket.date}
                  style={[
                    styles.barItem,
                    {
                      height:
                        bucket.tokens <= 0
                          ? 3
                          : Math.max(
                              4,
                              Math.round((bucket.tokens / denom) * 28),
                            ),
                      backgroundColor:
                        peakBucket > 0 && bucket.tokens === peakBucket
                          ? colors.text
                          : colors.separatorStrong,
                    },
                  ]}
                />
              ))}
            </View>
          ) : null}

          <Text style={[typography.footnote, { color: colors.textTertiary }]}>
            {[
              account.lsVersion ? `Antigravity LS v${account.lsVersion}` : null,
              billingModeLabel(copy, account.billingMode),
            ]
              .filter(Boolean)
              .join(" · ")}
          </Text>
        </View>
      ) : null}
    </View>
  );
}

const styles = StyleSheet.create({
  strip: {
    borderWidth: 1,
    borderRadius: 12,
    padding: spacing.md,
    gap: spacing.sm,
  },
  between: {
    flexDirection: "row",
    justifyContent: "space-between",
    alignItems: "center",
    gap: spacing.sm,
  },
  planBlock: { flex: 1, gap: 2 },
  planRow: { flexDirection: "row", alignItems: "center", gap: 6 },
  dot: { width: 6, height: 6, borderRadius: 3 },
  toggleBtn: { paddingVertical: 4, paddingHorizontal: 6 },
  metersCol: { gap: spacing.sm },
  meter: { gap: 4 },
  extraSection: {
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingTop: spacing.sm,
    gap: spacing.sm,
  },
  smallGap: { gap: 2 },
  barsRow: {
    flexDirection: "row",
    alignItems: "flex-end",
    gap: 4,
    height: 30,
  },
  barItem: { flex: 1, borderRadius: 2 },
});
