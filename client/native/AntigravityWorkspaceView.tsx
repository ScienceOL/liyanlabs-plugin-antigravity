import { useState } from "react";
import {
  Button,
  CapsuleContentViewport,
  Pressable,
  Select,
  StyleSheet,
  Text,
  View,
  spacing,
  typography,
  useThemeColors,
  useTranslation,
} from "@liyanlabs/plugin-ui";
import { useAntigravityWorkspace } from "../shared/hooks";
import type {
  AntigravityClientContext,
  CapsuleExtensionProps,
} from "../shared/hostTypes";
import {
  billingModeLabel,
  formatPercent,
  formatPlanBadge,
  homeKindLabel,
  labels,
} from "../shared/translations";
import { ConversationNative } from "./ConversationNative";
import { ThreadListNative } from "./ThreadListNative";
import { UsageSummaryNative } from "./UsageSummaryNative";

export interface AntigravityNativeViewProps extends CapsuleExtensionProps {
  context: AntigravityClientContext;
}

export function AntigravityWorkspaceView({
  context,
  address,
  visible,
  onAddressChange,
}: AntigravityNativeViewProps) {
  const { colors } = useThemeColors();
  const { i18n } = useTranslation();
  const copy = labels(i18n.resolvedLanguage);
  const model = useAntigravityWorkspace(context, {
    address,
    visible,
    onAddressChange,
  });
  const [homePickerOpen, setHomePickerOpen] = useState(false);
  const [quotaSheetOpen, setQuotaSheetOpen] = useState(false);

  const inThread = Boolean(model.selectedThreadId);
  const overviewLoaded = Boolean(model.overview.value);
  const activeThreadTitle =
    model.conversation.threadRead?.thread.title ||
    model.threadsList.threads.find(
      (entry) => entry.id === model.selectedThreadId,
    )?.title ||
    copy.untitledThread;

  const account = model.accountStatus;
  const planDisplay = account ? formatPlanBadge(copy, account) : null;
  const firstBucket =
    account && account.quotaAvailable
      ? account.buckets.find((bucket) => !bucket.disabled)
      : undefined;
  const firstUsed =
    firstBucket?.usedPercent !== undefined
      ? firstBucket.usedPercent
      : firstBucket?.remainingFraction !== undefined
        ? (1 - firstBucket.remainingFraction) * 100
        : undefined;

  const openThread = (threadId: string) => {
    setHomePickerOpen(false);
    setQuotaSheetOpen(false);
    model.selectThread(threadId);
  };

  const backToHub = () => {
    setQuotaSheetOpen(false);
    model.selectThread(null);
  };

  return (
    <View
      style={[styles.root, { backgroundColor: colors.surface }]}
      testID="antigravity-native-workspace"
    >
      <View style={[styles.header, { borderBottomColor: colors.separator }]}>
        <View style={styles.headerRow}>
          {inThread ? (
            <View style={styles.headerLeft}>
              <Pressable
                accessibilityRole="button"
                onPress={backToHub}
                style={styles.backBtn}
              >
                <Text
                  style={[
                    typography.captionMedium,
                    { color: colors.textSecondary },
                  ]}
                >
                  ‹ {copy.allThreads}
                </Text>
              </Pressable>
              <Text
                numberOfLines={1}
                style={[
                  typography.bodySemibold,
                  styles.flexTitle,
                  { color: colors.text },
                ]}
              >
                {activeThreadTitle}
              </Text>
            </View>
          ) : (
            <View style={styles.headerLeft}>
              <Text style={[typography.bodySemibold, { color: colors.text }]}>
                {copy.title}
              </Text>
              {model.homes.length > 1 ? (
                <Pressable
                  accessibilityRole="button"
                  onPress={() => setHomePickerOpen((current) => !current)}
                  style={styles.pillBtn}
                >
                  <Text
                    numberOfLines={1}
                    style={[typography.caption, { color: colors.textSecondary }]}
                  >
                    {model.activeHome?.label ?? copy.chooseHome}{" "}
                    {homePickerOpen ? "▴" : "▾"}
                  </Text>
                </Pressable>
              ) : null}
            </View>
          )}

          <View style={styles.headerRight}>
            {inThread && account ? (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={copy.usage}
                onPress={() => setQuotaSheetOpen((current) => !current)}
                style={[
                  styles.quotaPill,
                  {
                    borderColor: colors.separatorStrong,
                    backgroundColor: colors.surfaceRaised,
                  },
                ]}
              >
                <Text style={[typography.footnote, { color: colors.text }]}>
                  {[
                    planDisplay,
                    firstUsed !== undefined
                      ? formatPercent(firstUsed)
                      : account.billingMode !== "unknown"
                        ? billingModeLabel(copy, account.billingMode)
                        : null,
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </Text>
              </Pressable>
            ) : null}

            <Button
              size="sm"
              variant="ghost"
              fullWidth={false}
              loading={model.isRefreshing}
              onPress={model.refreshAll}
            >
              {copy.refresh}
            </Button>
          </View>
        </View>

        {!inThread && homePickerOpen && model.homes.length > 0 ? (
          <Select
            label={copy.home}
            value={model.activeHomeId}
            options={model.homes.map((home) => ({
              value: home.homeId,
              label: `${home.label} · ${homeKindLabel(copy, home.kind)}`,
            }))}
            onChange={(value) => {
              model.selectHome(value);
              setHomePickerOpen(false);
            }}
          />
        ) : null}

        {inThread && quotaSheetOpen ? (
          <UsageSummaryNative model={model} copy={copy} defaultExpanded />
        ) : null}

        {model.overviewError ? (
          <Text
            accessibilityRole="alert"
            style={[typography.caption, { color: colors.error }]}
          >
            {model.overviewError || copy.overviewFailed}
          </Text>
        ) : null}
        {overviewLoaded && !model.daemonRunning ? (
          <Text style={[typography.caption, { color: colors.warning }]}>
            {copy.offlineBanner}
          </Text>
        ) : null}
        {model.actionError ? (
          <Text
            accessibilityRole="alert"
            style={[typography.caption, { color: colors.error }]}
          >
            {model.actionError}
          </Text>
        ) : null}
      </View>

      <CapsuleContentViewport
        enabled={visible !== false}
        backgroundColor={colors.surface}
      >
        {inThread ? (
          <ConversationNative model={model} copy={copy} />
        ) : (
          <ThreadListNative
            model={model}
            copy={copy}
            onOpenThread={openThread}
          />
        )}
      </CapsuleContentViewport>
    </View>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1 },
  header: {
    paddingHorizontal: spacing.md,
    paddingVertical: spacing.sm,
    gap: spacing.sm,
    borderBottomWidth: StyleSheet.hairlineWidth,
  },
  headerRow: {
    flexDirection: "row",
    justifyContent: "space-between",
    alignItems: "center",
    gap: spacing.sm,
  },
  headerLeft: {
    flex: 1,
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.sm,
  },
  headerRight: {
    flexDirection: "row",
    alignItems: "center",
    gap: spacing.xs,
  },
  flexTitle: { flex: 1 },
  backBtn: { paddingVertical: 4, paddingRight: 4 },
  pillBtn: { paddingVertical: 4, paddingHorizontal: 6 },
  quotaPill: {
    borderWidth: 1,
    borderRadius: 999,
    paddingHorizontal: 10,
    paddingVertical: 4,
  },
});
