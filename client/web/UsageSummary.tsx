import { useState } from "react";
import { Loader } from "@liyanlabs/plugin-ui";
import type {
  AntigravityAccountStatus,
  AntigravityCreditsInfo,
  AntigravityQuotaBucket,
} from "../shared/contract";
import type { AntigravityWorkspaceModel } from "../shared/hooks";
import {
  billingModeLabel,
  formatClockTime,
  formatPercent,
  formatPlanBadge,
  formatTokens,
  type AntigravityLabels,
} from "../shared/translations";

function meterTone(percent: number): "warn" | "error" | undefined {
  if (percent >= 90) return "error";
  if (percent >= 75) return "warn";
  return undefined;
}

function resolveBucketUsedPercent(bucket: AntigravityQuotaBucket): number | null {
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

function formatResetLabel(copy: AntigravityLabels, resetTime?: string): string {
  if (!resetTime) return "";
  const parsed = new Date(resetTime);
  if (Number.isNaN(parsed.getTime())) return `${copy.resetsAt} ${resetTime}`;
  const diffMs = parsed.getTime() - Date.now();
  if (diffMs > 0 && diffMs < 24 * 60 * 60 * 1000) {
    return `${copy.resetsAt} ${parsed.toLocaleTimeString([], {
      hour: "2-digit",
      minute: "2-digit",
    })}`;
  }
  return `${copy.resetsAt} ${parsed.toLocaleDateString([], {
    month: "short",
    day: "numeric",
  })}`;
}

function QuotaMeter({
  bucket,
  copy,
  showUsedSuffix,
}: {
  bucket: AntigravityQuotaBucket;
  copy: AntigravityLabels;
  showUsedSuffix?: boolean;
}) {
  const usedPercent = resolveBucketUsedPercent(bucket);
  const resetLabel = formatResetLabel(copy, bucket.resetTime);
  const label = [bucket.displayName, bucket.window].filter(Boolean).join(" · ");

  if (usedPercent === null) {
    return (
      <div className="ag-plugin-meter">
        <div className="ag-plugin-meter-row">
          <span className="ag-plugin-meter-label">{label}</span>
          <span className="ag-plugin-meter-val">
            {bucket.remainingAmount ?? "—"}
          </span>
        </div>
        {resetLabel ? (
          <span className="ag-plugin-meter-foot">{resetLabel}</span>
        ) : null}
      </div>
    );
  }

  return (
    <div className="ag-plugin-meter">
      <div className="ag-plugin-meter-row">
        <span className="ag-plugin-meter-label">{label}</span>
        <span className="ag-plugin-meter-val">
          {formatPercent(usedPercent)}
          {showUsedSuffix ? ` ${copy.usedSuffix}` : ""}
        </span>
      </div>
      <div className="ag-plugin-meter-track">
        <div
          className="ag-plugin-meter-fill"
          data-tone={meterTone(usedPercent)}
          style={{ width: `${usedPercent}%` }}
        />
      </div>
      {resetLabel || bucket.remainingAmount ? (
        <span className="ag-plugin-meter-foot">
          {[
            bucket.remainingAmount
              ? `${bucket.remainingAmount} ${copy.remainingSuffix}`
              : null,
            resetLabel || null,
          ]
            .filter(Boolean)
            .join(" · ")}
        </span>
      ) : null}
    </div>
  );
}

function CreditsRows({
  promptCredits,
  flowCredits,
  copy,
}: {
  promptCredits?: AntigravityCreditsInfo;
  flowCredits?: AntigravityCreditsInfo;
  copy: AntigravityLabels;
}) {
  const formatCreditValue = (info?: AntigravityCreditsInfo): string | null => {
    if (!info) return null;
    if (info.available !== undefined && info.monthly !== undefined) {
      return `${info.available.toLocaleString()} / ${info.monthly.toLocaleString()}`;
    }
    if (info.available !== undefined) {
      return info.available.toLocaleString();
    }
    if (info.monthly !== undefined) {
      return info.monthly.toLocaleString();
    }
    return null;
  };

  const promptVal = formatCreditValue(promptCredits);
  const flowVal = formatCreditValue(flowCredits);
  if (!promptVal && !flowVal) return null;

  return (
    <>
      {promptVal ? (
        <div className="ag-plugin-credit-row">
          <span className="ag-plugin-muted">{copy.promptCredits}</span>
          <span className="ag-plugin-mono">{promptVal}</span>
        </div>
      ) : null}
      {flowVal ? (
        <div className="ag-plugin-credit-row">
          <span className="ag-plugin-muted">{copy.flowCredits}</span>
          <span className="ag-plugin-mono">{flowVal}</span>
        </div>
      ) : null}
    </>
  );
}

function SparklineBars({
  account,
  copy,
  compact,
}: {
  account: AntigravityAccountStatus;
  copy: AntigravityLabels;
  compact?: boolean;
}) {
  const buckets = account.localStats.daily.slice(-14);
  if (buckets.length === 0) return null;
  const peak = buckets.reduce((max, item) => Math.max(max, item.tokens), 0);
  const denom = Math.max(peak, 1);
  return (
    <div
      className="ag-plugin-bars"
      data-compact={compact ? "true" : "false"}
      aria-label={copy.dailyUsageTitle}
    >
      {buckets.map((bucket) => {
        const heightPct =
          bucket.tokens <= 0
            ? 10
            : Math.max(12, Math.round((bucket.tokens / denom) * 100));
        return (
          <div
            key={bucket.date}
            className="ag-plugin-bar-col"
            data-peak={peak > 0 && bucket.tokens === peak ? "true" : "false"}
            title={`${bucket.date}: ${formatTokens(bucket.tokens)}`}
            style={{ height: `${heightPct}%` }}
          />
        );
      })}
    </div>
  );
}

function statusDotTone(account: AntigravityAccountStatus): "ok" | "warn" | "muted" {
  if (!account.daemonRunning) return "muted";
  if (!account.account.hasValidAuth) return "warn";
  return "ok";
}

export function UsageStatusStrip({
  model,
  copy,
}: {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
}) {
  const [expanded, setExpanded] = useState(false);
  const account = model.accountStatus;

  if (model.accountResource.status === "loading" && !account) {
    return (
      <section className="ag-plugin-status-strip" aria-label={copy.usage}>
        <div className="ag-plugin-thread-meta">
          <Loader size={14} aria-hidden />
          <span>{copy.loadingUsage}</span>
        </div>
      </section>
    );
  }

  if (!account) {
    return null;
  }

  const activeBuckets = account.quotaAvailable
    ? account.buckets.filter((bucket) => !bucket.disabled)
    : [];
  const metaParts = [
    account.account.email || account.account.name,
    account.account.projectId,
    account.daemonRunning ? copy.daemonOnline : copy.daemonOffline,
  ].filter(Boolean);

  return (
    <section className="ag-plugin-status-strip" aria-label={copy.usage}>
      <div className="ag-plugin-status-top">
        <div className="ag-plugin-plan-id">
          <span className="ag-plugin-plan-badge">
            <span
              className="ag-plugin-dot"
              data-tone={statusDotTone(account)}
            />
            {formatPlanBadge(copy, account)}
          </span>
          <span className="ag-plugin-plan-meta">{metaParts.join(" · ")}</span>
        </div>

        <button
          type="button"
          className="ag-plugin-quiet-btn"
          aria-expanded={expanded}
          onClick={() => setExpanded((current) => !current)}
        >
          <span>{expanded ? copy.hideTrends : copy.usageTrends}</span>
          <svg
            width="11"
            height="11"
            viewBox="0 0 12 12"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            style={{
              transform: expanded ? "rotate(180deg)" : undefined,
              transition: "transform 140ms ease",
            }}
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

      {activeBuckets.length > 0 ? (
        <div className="ag-plugin-meters-grid">
          {activeBuckets.slice(0, 4).map((bucket) => (
            <QuotaMeter
              key={bucket.bucketId}
              bucket={bucket}
              copy={copy}
              showUsedSuffix
            />
          ))}
        </div>
      ) : account.billingMode === "gcp_paygo" ? (
        <div className="ag-plugin-meter-foot">{copy.paygoNoBucketNote}</div>
      ) : null}

      <CreditsRows
        promptCredits={account.promptCredits}
        flowCredits={account.flowCredits}
        copy={copy}
      />

      {expanded ? (
        <div className="ag-plugin-status-extra">
          <div className="ag-plugin-extra-row">
            <div className="ag-plugin-extra-stats">
              <span className="ag-plugin-extra-title">
                {copy.recent14Days}
              </span>
              <span className="ag-plugin-extra-nums">
                <strong>{account.localStats.totalThreads}</strong>{" "}
                {copy.localThreads} ·{" "}
                <strong>{formatTokens(account.localStats.totalTokens)}</strong>{" "}
                {copy.tokensLabel}
                {account.localStats.peakDayTokens > 0 ? (
                  <>
                    {" "}
                    · {copy.peakDaily}{" "}
                    <strong>
                      {formatTokens(account.localStats.peakDayTokens)}
                    </strong>
                  </>
                ) : null}
              </span>
            </div>
            <SparklineBars account={account} copy={copy} compact />
          </div>

          <div className="ag-plugin-env-foot">
            <span>
              {[
                account.lsVersion ? `Antigravity LS v${account.lsVersion}` : null,
                billingModeLabel(copy, account.billingMode),
                model.activeHome?.label,
              ]
                .filter(Boolean)
                .join(" · ")}
            </span>
            {account.fetchedAt ? (
              <span>
                {copy.updatedAt} {formatClockTime(account.fetchedAt)}
              </span>
            ) : null}
          </div>
        </div>
      ) : null}
    </section>
  );
}

export function UsagePopoverContent({
  model,
  copy,
}: {
  model: AntigravityWorkspaceModel;
  copy: AntigravityLabels;
}) {
  const account = model.accountStatus;

  if (!account) {
    return (
      <div className="ag-plugin-thread-meta">
        <Loader size={14} aria-hidden />
        <span>{copy.loadingUsage}</span>
      </div>
    );
  }

  const activeBuckets = account.quotaAvailable
    ? account.buckets.filter((bucket) => !bucket.disabled)
    : [];
  const contextUsage = model.conversation.threadRead?.contextUsage;

  return (
    <>
      <div className="ag-plugin-qpop-head">
        <div>
          <div className="ag-plugin-qpop-email">
            {account.account.email ||
              account.account.name ||
              formatPlanBadge(copy, account)}
          </div>
          <div className="ag-plugin-qpop-sub">
            {[
              formatPlanBadge(copy, account),
              account.account.projectId,
              account.account.location,
            ]
              .filter(Boolean)
              .join(" · ")}
          </div>
        </div>
        <span
          className="ag-plugin-chip"
          data-tone={account.daemonRunning ? "ok" : "warn"}
        >
          {account.daemonRunning ? copy.daemonOnline : copy.daemonOffline}
        </span>
      </div>

      {activeBuckets.length > 0 ? (
        <div className="ag-plugin-qpop-section">
          {activeBuckets.slice(0, 4).map((bucket) => (
            <QuotaMeter key={bucket.bucketId} bucket={bucket} copy={copy} />
          ))}
        </div>
      ) : account.billingMode === "gcp_paygo" ? (
        <div className="ag-plugin-qpop-section">
          <span className="ag-plugin-meter-foot">{copy.paygoNoBucketNote}</span>
        </div>
      ) : null}

      {contextUsage &&
      contextUsage.estimatedTokensUsed !== undefined &&
      contextUsage.maxContextTokens ? (
        <div className="ag-plugin-qpop-section">
          <div className="ag-plugin-meter-row">
            <span className="ag-plugin-muted">{copy.contextLabel}</span>
            <span className="ag-plugin-mono">
              {formatTokens(contextUsage.estimatedTokensUsed)} /{" "}
              {formatTokens(contextUsage.maxContextTokens)}
            </span>
          </div>
        </div>
      ) : null}

      <CreditsRows
        promptCredits={account.promptCredits}
        flowCredits={account.flowCredits}
        copy={copy}
      />

      <div className="ag-plugin-qpop-section">
        <div className="ag-plugin-meter-row">
          <span className="ag-plugin-muted">{copy.recent14Days}</span>
          <span className="ag-plugin-extra-nums">
            <strong>{account.localStats.totalThreads}</strong>{" "}
            {copy.tabsThreads} ·{" "}
            <strong>{formatTokens(account.localStats.totalTokens)}</strong>
          </span>
        </div>
        <SparklineBars account={account} copy={copy} />
      </div>

      <div className="ag-plugin-env-foot">
        <span>
          {account.lsVersion ? `LS v${account.lsVersion}` : copy.title}
        </span>
        <button
          type="button"
          className="ag-plugin-quiet-btn"
          style={{ height: 22, padding: "0 6px" }}
          onClick={model.refreshAll}
        >
          {copy.refresh}
        </button>
      </div>
    </>
  );
}
