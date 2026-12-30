export const styles = `
.ag-plugin-root{container-type:inline-size;color-scheme:light;display:flex;flex-direction:column;height:100%;min-height:0;min-width:0;position:relative;background:var(--ag-bg);color:var(--ag-fg);font-size:13.5px;line-height:1.5;-webkit-font-smoothing:antialiased;--ag-bg:var(--background,#ffffff);--ag-card:var(--card,#fafafa);--ag-surface:var(--card,#ffffff);--ag-surface-subtle:var(--accent,#f3f4f6);--ag-hover:rgba(0,0,0,0.04);--ag-active:rgba(0,0,0,0.075);--ag-border:var(--border,rgba(0,0,0,0.075));--ag-border-strong:rgba(0,0,0,0.13);--ag-fg:var(--foreground,#141416);--ag-fg-secondary:#52525b;--ag-muted:var(--muted-foreground,#8a8a93);--ag-primary:#141416;--ag-primary-fg:#ffffff;--ag-bar-track:rgba(0,0,0,0.08);--ag-bar-fill:#18181b;--ag-spark:rgba(0,0,0,0.14);--ag-spark-peak:#18181b;--ag-shadow-card:0 1px 2px rgba(0,0,0,0.03);--ag-shadow-composer:0 6px 24px rgba(0,0,0,0.05);--ag-shadow-pop:0 18px 48px rgba(0,0,0,0.14),0 0 0 1px rgba(0,0,0,0.07);--ag-scroll-thumb:rgba(115,115,115,0.22);--ag-scroll-thumb-active:rgba(115,115,115,0.38);--ag-scroll-thumb-hover:rgba(115,115,115,0.58);--ag-ok-dot:#22c55e;--ag-ok-bg:rgba(22,163,74,0.1);--ag-ok-fg:#15803d;--ag-ok-bd:rgba(22,163,74,0.25);--ag-busy-dot:#2563eb;--ag-busy-bg:rgba(37,99,235,0.09);--ag-busy-fg:#2563eb;--ag-busy-bd:rgba(37,99,235,0.24);--ag-warn-dot:#f59e0b;--ag-warn-bg:rgba(217,119,6,0.07);--ag-warn-fg:#b45309;--ag-warn-bd:rgba(217,119,6,0.28);--ag-err-bg:rgba(220,38,38,0.08);--ag-err-fg:#dc2626;--ag-err-bd:rgba(220,38,38,0.24)}
.ag-plugin-root[data-theme="dark"],.dark .ag-plugin-root{color-scheme:dark;--ag-bg:var(--background,#0c0c0e);--ag-card:#111114;--ag-surface:#131316;--ag-surface-subtle:#18181c;--ag-hover:rgba(255,255,255,0.042);--ag-active:rgba(255,255,255,0.08);--ag-border:var(--border,rgba(255,255,255,0.07));--ag-border-strong:rgba(255,255,255,0.13);--ag-fg:var(--foreground,#f4f4f5);--ag-fg-secondary:#a1a1aa;--ag-muted:var(--muted-foreground,#71717a);--ag-primary:#f4f4f5;--ag-primary-fg:#0c0c0e;--ag-bar-track:rgba(255,255,255,0.09);--ag-bar-fill:#e4e4e7;--ag-spark:rgba(255,255,255,0.16);--ag-spark-peak:#f4f4f5;--ag-shadow-card:0 1px 2px rgba(0,0,0,0.25);--ag-shadow-composer:0 10px 32px rgba(0,0,0,0.38);--ag-shadow-pop:0 24px 64px rgba(0,0,0,0.68),0 0 0 1px rgba(255,255,255,0.09);--ag-scroll-thumb:rgba(255,255,255,0.16);--ag-scroll-thumb-active:rgba(255,255,255,0.28);--ag-scroll-thumb-hover:rgba(255,255,255,0.46);--ag-ok-dot:#4ade80;--ag-ok-bg:rgba(74,222,128,0.12);--ag-ok-fg:#4ade80;--ag-ok-bd:rgba(74,222,128,0.25);--ag-busy-dot:#60a5fa;--ag-busy-bg:rgba(96,165,250,0.12);--ag-busy-fg:#60a5fa;--ag-busy-bd:rgba(96,165,250,0.26);--ag-warn-dot:#fbbf24;--ag-warn-bg:rgba(251,191,36,0.075);--ag-warn-fg:#fbbf24;--ag-warn-bd:rgba(251,191,36,0.24);--ag-err-bg:rgba(248,113,113,0.1);--ag-err-fg:#f87171;--ag-err-bd:rgba(248,113,113,0.26)}
.ag-plugin-root *{box-sizing:border-box}
.ag-plugin-root h2,.ag-plugin-root h3,.ag-plugin-root h4,.ag-plugin-root p{margin:0}
.ag-plugin-mono{font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;font-variant-numeric:tabular-nums}
.ag-plugin-muted{color:var(--ag-muted)}
.ag-plugin-dot{width:6px;height:6px;border-radius:999px;flex-shrink:0;display:inline-block}
.ag-plugin-dot[data-tone="ok"]{background:var(--ag-ok-dot)}
.ag-plugin-dot[data-tone="warn"]{background:var(--ag-warn-dot)}
.ag-plugin-dot[data-tone="busy"]{background:var(--ag-busy-dot)}
.ag-plugin-dot[data-tone="error"]{background:var(--ag-err-fg)}
.ag-plugin-dot[data-tone="muted"]{background:var(--ag-muted)}
.ag-plugin-topbar{height:52px;flex-shrink:0;border-bottom:1px solid var(--ag-border);padding:0 20px;display:flex;align-items:center;justify-content:space-between;gap:12px;background:var(--ag-bg);position:relative;z-index:20}
.ag-plugin-topbar-left{display:flex;align-items:center;gap:8px;min-width:0;flex:1}
.ag-plugin-topbar-right{display:flex;align-items:center;gap:8px;flex-shrink:0}
.ag-plugin-title{font-size:14px;font-weight:600;letter-spacing:-0.01em;color:var(--ag-fg);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ag-plugin-divider-v{width:1px;height:14px;background:var(--ag-border-strong);flex-shrink:0}
.ag-plugin-quiet-btn{appearance:none;border:0;background:transparent;color:var(--ag-fg-secondary);display:inline-flex;align-items:center;gap:5px;height:28px;padding:0 8px;border-radius:7px;font-size:12.5px;cursor:pointer;min-width:0;transition:background-color 140ms ease,color 140ms ease}
.ag-plugin-quiet-btn:hover,.ag-plugin-quiet-btn[data-open="true"]{background:var(--ag-hover);color:var(--ag-fg)}
.ag-plugin-quiet-btn:disabled{opacity:0.45;cursor:not-allowed}
.ag-plugin-icon-btn{appearance:none;border:0;background:transparent;color:var(--ag-fg-secondary);width:28px;height:28px;border-radius:7px;display:inline-flex;align-items:center;justify-content:center;cursor:pointer;flex-shrink:0;transition:background-color 140ms ease,color 140ms ease}
.ag-plugin-icon-btn:hover,.ag-plugin-icon-btn[data-open="true"]{background:var(--ag-hover);color:var(--ag-fg)}
.ag-plugin-icon-btn:disabled{opacity:0.45;cursor:not-allowed}
.ag-plugin-spin{animation:ag-plugin-spin 900ms linear infinite}
@keyframes ag-plugin-spin{from{transform:rotate(0deg)}to{transform:rotate(360deg)}}
.ag-plugin-quota-pill{appearance:none;border:1px solid var(--ag-border);background:var(--ag-card);color:var(--ag-fg-secondary);border-radius:999px;height:28px;padding:0 11px;font-size:12px;display:inline-flex;align-items:center;gap:7px;cursor:pointer;font-variant-numeric:tabular-nums;white-space:nowrap;transition:border-color 140ms ease,background-color 140ms ease,color 140ms ease}
.ag-plugin-quota-pill:hover,.ag-plugin-quota-pill[data-open="true"]{border-color:var(--ag-border-strong);background:var(--ag-surface-subtle);color:var(--ag-fg)}
.ag-plugin-quota-pill strong{font-weight:600;color:var(--ag-fg)}
.ag-plugin-sep{opacity:0.4}
.ag-plugin-chip{display:inline-flex;align-items:center;gap:4px;border:1px solid var(--ag-border);border-radius:999px;padding:1px 8px;font-size:11px;line-height:1.5;white-space:nowrap;background:var(--ag-surface-subtle);color:var(--ag-muted)}
.ag-plugin-chip[data-tone="ok"]{background:var(--ag-ok-bg);color:var(--ag-ok-fg);border-color:var(--ag-ok-bd)}
.ag-plugin-chip[data-tone="busy"]{background:var(--ag-busy-bg);color:var(--ag-busy-fg);border-color:var(--ag-busy-bd)}
.ag-plugin-chip[data-tone="warn"]{background:var(--ag-warn-bg);color:var(--ag-warn-fg);border-color:var(--ag-warn-bd)}
.ag-plugin-chip[data-tone="error"]{background:var(--ag-err-bg);color:var(--ag-err-fg);border-color:var(--ag-err-bd)}
.ag-plugin-banner{padding:8px 20px;border-bottom:1px solid var(--ag-border);font-size:12px;display:flex;align-items:center;justify-content:center;gap:8px;flex-shrink:0}
.ag-plugin-banner[data-tone="error"]{background:var(--ag-err-bg);color:var(--ag-err-fg)}
.ag-plugin-banner[data-tone="warn"]{background:var(--ag-warn-bg);color:var(--ag-warn-fg)}
.ag-plugin-hub{flex:1;min-height:0;overflow-y:auto;overflow-x:hidden;overscroll-behavior:contain;padding:24px 20px 48px}
.ag-plugin-hub-inner{max-width:760px;margin:0 auto;display:flex;flex-direction:column;gap:20px}
.ag-plugin-status-strip{background:var(--ag-card);border:1px solid var(--ag-border);border-radius:14px;padding:15px 18px;box-shadow:var(--ag-shadow-card);display:flex;flex-direction:column;gap:13px}
.ag-plugin-status-top{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}
.ag-plugin-plan-id{display:flex;align-items:center;gap:8px;min-width:0;flex-wrap:wrap}
.ag-plugin-plan-badge{display:inline-flex;align-items:center;gap:6px;font-size:13px;font-weight:600;color:var(--ag-fg)}
.ag-plugin-plan-meta{font-size:12px;color:var(--ag-muted);overflow:hidden;text-overflow:ellipsis}
.ag-plugin-meters-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:24px}
.ag-plugin-meter{display:flex;flex-direction:column;gap:5px}
.ag-plugin-meter-row{display:flex;align-items:baseline;justify-content:space-between;gap:8px;font-size:12px;font-variant-numeric:tabular-nums}
.ag-plugin-meter-label{color:var(--ag-fg-secondary)}
.ag-plugin-meter-val{font-weight:600;color:var(--ag-fg)}
.ag-plugin-meter-track{height:4px;border-radius:999px;background:var(--ag-bar-track);overflow:hidden}
.ag-plugin-meter-fill{height:100%;border-radius:999px;background:var(--ag-bar-fill);transition:width 150ms ease}
.ag-plugin-meter-fill[data-tone="warn"]{background:var(--ag-warn-dot)}
.ag-plugin-meter-fill[data-tone="error"]{background:var(--ag-err-fg)}
.ag-plugin-meter-foot{font-size:11.5px;color:var(--ag-muted);font-variant-numeric:tabular-nums}
.ag-plugin-status-extra{padding-top:13px;border-top:1px solid var(--ag-border);display:flex;flex-direction:column;gap:12px}
.ag-plugin-extra-row{display:flex;align-items:flex-end;justify-content:space-between;gap:20px;flex-wrap:wrap}
.ag-plugin-extra-stats{display:flex;flex-direction:column;gap:3px}
.ag-plugin-extra-title{font-size:12px;font-weight:500;color:var(--ag-fg-secondary)}
.ag-plugin-extra-nums{font-size:12px;color:var(--ag-muted);font-variant-numeric:tabular-nums}
.ag-plugin-extra-nums strong{color:var(--ag-fg);font-weight:600}
.ag-plugin-bars{display:flex;align-items:flex-end;gap:4px;height:30px}
.ag-plugin-bars[data-compact="true"]{width:216px;flex-shrink:0}
.ag-plugin-bar-col{flex:1;min-width:4px;min-height:3px;border-radius:2.5px;background:var(--ag-spark)}
.ag-plugin-bar-col[data-peak="true"]{background:var(--ag-spark-peak)}
.ag-plugin-env-foot{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:11.5px;color:var(--ag-muted);flex-wrap:wrap}
.ag-plugin-inline-alert{padding:8px 11px;border-radius:9px;font-size:12px;border:1px solid var(--ag-err-bd);background:var(--ag-err-bg);color:var(--ag-err-fg)}
.ag-plugin-credit-row{display:flex;align-items:center;justify-content:space-between;gap:10px;padding:7px 10px;border-radius:9px;border:1px solid var(--ag-border);background:var(--ag-bg);font-size:12px}
.ag-plugin-composer-box{background:var(--ag-surface);border:1px solid var(--ag-border-strong);border-radius:16px;padding:12px 14px 10px;box-shadow:var(--ag-shadow-composer);position:relative;display:flex;flex-direction:column;gap:8px;transition:border-color 140ms ease}
.ag-plugin-composer-box:focus-within{border-color:var(--ag-muted)}
.ag-plugin-composer-textarea{width:100%;border:0;outline:none;background:transparent;resize:none;font:inherit;font-size:13.5px;line-height:1.55;min-height:44px;max-height:160px;color:var(--ag-fg);overscroll-behavior:contain;padding:0}
.ag-plugin-composer-textarea::placeholder{color:var(--ag-muted)}
.ag-plugin-composer-bar{display:flex;align-items:center;justify-content:space-between;gap:8px}
.ag-plugin-composer-meta{display:flex;align-items:center;gap:4px;min-width:0;flex-wrap:wrap}
.ag-plugin-meta-chip{appearance:none;border:0;background:transparent;color:var(--ag-muted);display:inline-flex;align-items:center;gap:5px;height:26px;padding:0 8px;border-radius:7px;font-size:12px;cursor:pointer;white-space:nowrap;max-width:260px;transition:background-color 140ms ease,color 140ms ease}
.ag-plugin-meta-chip:hover,.ag-plugin-meta-chip[data-open="true"]{background:var(--ag-hover);color:var(--ag-fg-secondary)}
.ag-plugin-meta-chip span{overflow:hidden;text-overflow:ellipsis}
.ag-plugin-send-group{display:flex;align-items:center;gap:8px;flex-shrink:0}
.ag-plugin-send-btn{appearance:none;border:0;width:30px;height:30px;border-radius:999px;background:var(--ag-primary);color:var(--ag-primary-fg);display:inline-flex;align-items:center;justify-content:center;cursor:pointer;flex-shrink:0;transition:opacity 140ms ease,transform 120ms ease}
.ag-plugin-send-btn:hover:not(:disabled){opacity:0.88}
.ag-plugin-send-btn:active:not(:disabled){transform:scale(0.95)}
.ag-plugin-send-btn:disabled{opacity:0.35;cursor:not-allowed}
.ag-plugin-list-section{display:flex;flex-direction:column;gap:6px}
.ag-plugin-list-toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:0 2px 4px;flex-wrap:wrap}
.ag-plugin-seg-tabs{display:inline-flex;align-items:center;gap:16px}
.ag-plugin-seg-tab{appearance:none;border:0;background:transparent;font-size:13px;color:var(--ag-muted);padding:2px 0;cursor:pointer;transition:color 140ms ease}
.ag-plugin-seg-tab:hover{color:var(--ag-fg-secondary)}
.ag-plugin-seg-tab[aria-pressed="true"]{color:var(--ag-fg);font-weight:600}
.ag-plugin-list-filters{display:flex;align-items:center;gap:8px}
.ag-plugin-search-wrap{display:inline-flex;align-items:center;gap:6px;height:28px;padding:0 9px;border-radius:8px;border:1px solid var(--ag-border);background:var(--ag-card);color:var(--ag-muted)}
.ag-plugin-search-wrap:focus-within{border-color:var(--ag-border-strong);color:var(--ag-fg-secondary)}
.ag-plugin-search-input{border:0;outline:none;background:transparent;width:150px;font:inherit;font-size:12px;color:var(--ag-fg)}
.ag-plugin-search-input::placeholder{color:var(--ag-muted)}
.ag-plugin-rows{display:flex;flex-direction:column;border-top:1px solid var(--ag-border)}
.ag-plugin-row{display:flex;align-items:flex-start;justify-content:space-between;gap:16px;padding:12px 12px;border-bottom:1px solid var(--ag-border);position:relative;transition:background-color 120ms ease}
.ag-plugin-row:hover{background:var(--ag-hover)}
.ag-plugin-row-btn{appearance:none;border:0;background:transparent;color:inherit;text-align:left;padding:0;cursor:pointer;display:flex;align-items:flex-start;justify-content:space-between;gap:16px;width:100%;min-width:0}
.ag-plugin-row-body{min-width:0;flex:1;display:flex;flex-direction:column;gap:3px}
.ag-plugin-row-title-line{display:flex;align-items:center;gap:8px;min-width:0}
.ag-plugin-row-title{font-size:13.5px;font-weight:500;color:var(--ag-fg);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ag-plugin-row-snippet{font-size:12.5px;color:var(--ag-muted);white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ag-plugin-row-right{display:flex;align-items:center;gap:12px;flex-shrink:0;padding-top:1px;position:relative}
.ag-plugin-row-folder{font-size:12px;color:var(--ag-muted);max-width:136px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.ag-plugin-row-time{font-size:12px;color:var(--ag-muted);font-variant-numeric:tabular-nums;min-width:52px;text-align:right;transition:opacity 120ms ease}
.ag-plugin-row:hover .ag-plugin-row-time,.ag-plugin-row[data-menu-open="true"] .ag-plugin-row-time{opacity:0}
.ag-plugin-row-more{appearance:none;border:0;background:transparent;position:absolute;right:12px;top:12px;width:24px;height:24px;border-radius:6px;display:inline-flex;align-items:center;justify-content:center;color:var(--ag-muted);cursor:pointer;opacity:0;pointer-events:none;transition:opacity 120ms ease,background-color 120ms ease,color 120ms ease}
.ag-plugin-row:hover .ag-plugin-row-more,.ag-plugin-row:focus-within .ag-plugin-row-more,.ag-plugin-row[data-menu-open="true"] .ag-plugin-row-more{opacity:1;pointer-events:auto}
.ag-plugin-row-more:hover{background:var(--ag-active);color:var(--ag-fg)}
.ag-plugin-rename-row{display:flex;gap:6px;align-items:center;width:100%}
.ag-plugin-status-pill{display:inline-flex;align-items:center;gap:5px;font-size:11px;font-weight:500;padding:1px 7px;border-radius:999px;flex-shrink:0}
.ag-plugin-status-pill[data-tone="warn"]{color:var(--ag-warn-fg);background:var(--ag-warn-bg);border:1px solid var(--ag-warn-bd)}
.ag-plugin-status-pill[data-tone="busy"]{color:var(--ag-busy-fg);background:var(--ag-busy-bg)}
.ag-plugin-status-pill[data-tone="error"]{color:var(--ag-err-fg);background:var(--ag-err-bg)}
.ag-plugin-thread-view{flex:1;min-height:0;display:flex;flex-direction:column;position:relative;background:var(--ag-bg)}
.ag-plugin-timeline{flex:1;min-height:0;overflow-y:auto;overflow-x:hidden;overscroll-behavior:contain;padding:20px 20px 28px}
.ag-plugin-reading-col{max-width:720px;margin:0 auto;display:flex;flex-direction:column;gap:18px}
.ag-plugin-load-more{appearance:none;border:0;background:transparent;align-self:center;font-size:12px;color:var(--ag-muted);padding:5px 12px;border-radius:999px;cursor:pointer;display:inline-flex;align-items:center;gap:6px}
.ag-plugin-load-more:hover:not(:disabled){background:var(--ag-hover);color:var(--ag-fg-secondary)}
.ag-plugin-turn{display:flex;flex-direction:column;gap:10px}
.ag-plugin-turn-meta{display:flex;align-items:center;gap:6px;font-size:12px;color:var(--ag-muted)}
.ag-plugin-bubble-user{align-self:flex-end;max-width:82%;background:var(--ag-surface-subtle);border:1px solid var(--ag-border);border-radius:16px 16px 4px 16px;padding:10px 14px;font-size:13.5px;line-height:1.62;color:var(--ag-fg);white-space:pre-wrap;overflow-wrap:anywhere}
.ag-plugin-trace{display:flex;flex-direction:column}
.ag-plugin-trace-trigger{appearance:none;border:0;background:transparent;display:flex;align-items:center;gap:8px;padding:4px 8px;margin:0 -8px;border-radius:7px;font-size:12.5px;color:var(--ag-muted);text-align:left;cursor:pointer;width:calc(100% + 16px);transition:background-color 120ms ease,color 120ms ease}
.ag-plugin-trace-trigger:hover{background:var(--ag-hover);color:var(--ag-fg-secondary)}
.ag-plugin-trace-chev{width:12px;font-size:10px;text-align:center;flex-shrink:0;transition:transform 140ms ease;display:inline-block}
.ag-plugin-trace-trigger[aria-expanded="true"] .ag-plugin-trace-chev{transform:rotate(90deg)}
.ag-plugin-trace-kind{flex-shrink:0}
.ag-plugin-trace-summary{white-space:nowrap;overflow:hidden;text-overflow:ellipsis;min-width:0;flex:1}
.ag-plugin-trace-exit{font-size:11.5px;flex-shrink:0}
.ag-plugin-trace-exit[data-tone="ok"]{color:var(--ag-ok-fg)}
.ag-plugin-trace-exit[data-tone="error"]{color:var(--ag-err-fg)}
.ag-plugin-trace-exit[data-tone="busy"]{color:var(--ag-busy-fg)}
.ag-plugin-trace-body{margin:4px 0 6px 20px;display:flex;flex-direction:column;gap:6px}
.ag-plugin-codeblock{margin:0;padding:9px 12px;border-radius:10px;background:var(--ag-card);border:1px solid var(--ag-border);overflow:auto;overscroll-behavior:contain;max-height:260px;font-size:11.5px;line-height:1.55;color:var(--ag-fg-secondary);white-space:pre-wrap;overflow-wrap:anywhere}
.ag-plugin-diff{margin:0;padding:9px 12px;border-radius:10px;background:var(--ag-card);border:1px solid var(--ag-border);overflow:auto;overscroll-behavior:contain;max-height:260px;font-size:11.5px;line-height:1.55;color:var(--ag-fg-secondary);white-space:pre}
.ag-plugin-error-card{border:1px solid var(--ag-err-bd);border-radius:10px;padding:10px 12px;background:var(--ag-err-bg);color:var(--ag-err-fg);font-size:12.5px;white-space:pre-wrap;overflow-wrap:anywhere}
.ag-plugin-approval{border:1px solid var(--ag-warn-bd);border-radius:12px;padding:14px 16px;background:var(--ag-warn-bg);display:flex;flex-direction:column;gap:10px}
.ag-plugin-approval-head{display:flex;align-items:center;justify-content:space-between;gap:8px;font-size:13px;font-weight:600}
.ag-plugin-approval-title{display:inline-flex;align-items:center;gap:8px;color:var(--ag-fg)}
.ag-plugin-approval-tag{font-size:11.5px;font-weight:500;color:var(--ag-warn-fg)}
.ag-plugin-approval-actions{display:flex;flex-wrap:wrap;gap:8px;align-items:center}
.ag-plugin-question{display:flex;flex-direction:column;gap:6px;padding:10px;border-radius:8px;background:var(--ag-card);border:1px solid var(--ag-border)}
.ag-plugin-option-row{display:flex;flex-wrap:wrap;gap:6px}
.ag-plugin-thread-composer-wrap{flex-shrink:0;padding:8px 20px 18px;background:var(--ag-bg)}
.ag-plugin-thread-composer-inner{max-width:720px;margin:0 auto}
.ag-plugin-popover{position:absolute;background:var(--ag-surface);border-radius:14px;box-shadow:var(--ag-shadow-pop);z-index:60;overscroll-behavior:contain}
.ag-plugin-quota-popover{top:48px;right:16px;width:316px;max-height:min(76vh,540px);overflow-y:auto;padding:16px;display:flex;flex-direction:column;gap:13px}
.ag-plugin-qpop-head{display:flex;align-items:flex-start;justify-content:space-between;gap:10px;padding-bottom:12px;border-bottom:1px solid var(--ag-border)}
.ag-plugin-qpop-email{font-size:13px;font-weight:600;color:var(--ag-fg);word-break:break-all}
.ag-plugin-qpop-sub{font-size:11.5px;color:var(--ag-muted);margin-top:2px}
.ag-plugin-qpop-section{padding-bottom:12px;border-bottom:1px solid var(--ag-border);display:flex;flex-direction:column;gap:10px}
.ag-plugin-menu-popover{width:184px;padding:5px;border-radius:10px;display:flex;flex-direction:column;gap:1px}
.ag-plugin-menu-item{appearance:none;border:0;background:transparent;display:flex;align-items:center;justify-content:space-between;gap:8px;width:100%;min-height:30px;padding:5px 9px;border-radius:6px;font-size:12.5px;color:var(--ag-fg-secondary);text-align:left;cursor:pointer}
.ag-plugin-menu-item:hover:not(:disabled){background:var(--ag-hover);color:var(--ag-fg)}
.ag-plugin-menu-item:disabled{opacity:0.45;cursor:not-allowed}
.ag-plugin-menu-item[data-tone="danger"]{color:var(--ag-err-fg)}
.ag-plugin-menu-item[data-tone="danger"]:hover:not(:disabled){background:var(--ag-err-bg)}
.ag-plugin-switcher-popover{top:48px;left:16px;width:min(320px,calc(100% - 32px));max-height:340px;overflow-y:auto;padding:8px;display:flex;flex-direction:column;gap:2px}
.ag-plugin-switcher-label{font-size:11px;color:var(--ag-muted);padding:4px 8px 6px}
.ag-plugin-switcher-item{appearance:none;border:0;background:transparent;display:flex;flex-direction:column;gap:2px;width:100%;padding:8px 9px;border-radius:8px;text-align:left;cursor:pointer;color:var(--ag-fg)}
.ag-plugin-switcher-item:hover{background:var(--ag-hover)}
.ag-plugin-switcher-item[data-active="true"]{background:var(--ag-active)}
.ag-plugin-switcher-title{font-size:12.5px;font-weight:500;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.ag-plugin-switcher-sub{font-size:11.5px;color:var(--ag-muted)}
.ag-plugin-options-popover{bottom:calc(100% + 8px);left:10px;width:min(312px,calc(100% - 20px));max-height:360px;overflow-y:auto;padding:12px;display:flex;flex-direction:column;gap:10px}
.ag-plugin-composer-box[data-mode="hub"] .ag-plugin-options-popover{top:calc(100% + 8px);bottom:auto}
.ag-plugin-composer-box[data-mode="thread"] .ag-plugin-options-popover{bottom:calc(100% + 8px);top:auto}
.ag-plugin-opt-group{display:flex;flex-direction:column;gap:5px}
.ag-plugin-opt-label{font-size:11px;color:var(--ag-muted)}
.ag-plugin-opt-pills{display:flex;flex-wrap:wrap;gap:5px}
.ag-plugin-opt-pill{appearance:none;font-size:11.5px;padding:4px 8px;border-radius:6px;border:1px solid var(--ag-border);background:transparent;color:var(--ag-fg-secondary);cursor:pointer;transition:background-color 120ms ease,color 120ms ease,border-color 120ms ease}
.ag-plugin-opt-pill:hover{background:var(--ag-hover);color:var(--ag-fg)}
.ag-plugin-opt-pill[data-selected="true"]{background:var(--ag-primary);color:var(--ag-primary-fg);border-color:var(--ag-primary)}
.ag-plugin-empty-state{padding:36px 16px;text-align:center;color:var(--ag-muted);font-size:13px}
.ag-plugin-root textarea{overscroll-behavior:contain}
.ag-plugin-root::-webkit-scrollbar,.ag-plugin-root ::-webkit-scrollbar{width:8px;height:8px}
.ag-plugin-root::-webkit-scrollbar-track,.ag-plugin-root::-webkit-scrollbar-track,.ag-plugin-root::-webkit-scrollbar-corner,.ag-plugin-root ::-webkit-scrollbar-corner{background:transparent}
.ag-plugin-root::-webkit-scrollbar-button,.ag-plugin-root ::-webkit-scrollbar-button{display:none;width:0;height:0}
.ag-plugin-root::-webkit-scrollbar-thumb,.ag-plugin-root ::-webkit-scrollbar-thumb{background-color:var(--ag-scroll-thumb);border:2px solid transparent;background-clip:content-box;border-radius:999px;min-height:28px;min-width:28px}
.ag-plugin-hub:hover::-webkit-scrollbar-thumb,.ag-plugin-timeline:hover::-webkit-scrollbar-thumb,.ag-plugin-popover:hover::-webkit-scrollbar-thumb,.ag-plugin-codeblock:hover::-webkit-scrollbar-thumb,.ag-plugin-diff:hover::-webkit-scrollbar-thumb,.ag-plugin-root textarea:hover::-webkit-scrollbar-thumb{background-color:var(--ag-scroll-thumb-active)}
.ag-plugin-root::-webkit-scrollbar-thumb:hover,.ag-plugin-root ::-webkit-scrollbar-thumb:hover{background-color:var(--ag-scroll-thumb-hover)}
@supports not selector(::-webkit-scrollbar){
  .ag-plugin-hub,.ag-plugin-timeline,.ag-plugin-popover,.ag-plugin-codeblock,.ag-plugin-diff,.ag-plugin-root textarea{scrollbar-width:thin;scrollbar-color:var(--ag-scroll-thumb-active) transparent}
}
.ag-plugin-section{border:1px solid var(--ag-border);border-radius:8px;padding:10px;display:grid;gap:8px;background:var(--background,transparent)}
.ag-plugin-section-head{display:flex;align-items:center;justify-content:space-between;gap:6px;font-size:12px;font-weight:600}
.ag-plugin-settings{height:auto;padding:16px;gap:12px;background:transparent}
.ag-plugin-settings-head{display:flex;flex-wrap:wrap;align-items:flex-start;justify-content:space-between;gap:10px}
.ag-plugin-settings-title{display:grid;gap:4px;min-width:0;flex:1}
.ag-plugin-settings-title h3{font-size:14px;font-weight:600}
.ag-plugin-settings-chips{display:flex;flex-wrap:wrap;align-items:center;gap:6px}
.ag-plugin-settings-homes{display:grid;gap:8px}
.ag-plugin-settings-home{border:1px solid var(--ag-border);border-radius:8px;padding:8px 10px;display:grid;gap:4px;background:var(--ag-surface)}
.ag-plugin-settings-home-row{display:flex;flex-wrap:wrap;align-items:center;gap:6px}
.ag-plugin-settings-home-meta{display:flex;flex-wrap:wrap;align-items:center;gap:8px;font-size:12px}
.ag-plugin-thread-meta{display:flex;flex-wrap:wrap;gap:6px;align-items:center;font-size:12px;color:var(--ag-muted)}
@container(max-width:560px){
  .ag-plugin-topbar{padding:0 12px}
  .ag-plugin-hub{padding:16px 12px 36px}
  .ag-plugin-meters-grid{grid-template-columns:minmax(0,1fr);gap:14px}
  .ag-plugin-timeline{padding:14px 12px 22px}
  .ag-plugin-thread-composer-wrap{padding:6px 12px 14px}
  .ag-plugin-row-folder{display:none}
  .ag-plugin-search-input{width:112px}
  .ag-plugin-bars[data-compact="true"]{width:100%}
}
@media(hover:none){.ag-plugin-row-right{padding-right:28px}.ag-plugin-row-more{opacity:0.75;pointer-events:auto}.ag-plugin-row:hover .ag-plugin-row-time{opacity:1}}
@media(prefers-reduced-motion:reduce){.ag-plugin-meter-fill,.ag-plugin-trace-chev,.ag-plugin-spin{transition:none;animation:none}}
.ag-plugin-prose{font-size:14px;line-height:1.72;color:var(--ag-fg);overflow-wrap:anywhere}
.ag-plugin-md{display:flex;flex-direction:column;gap:8px;min-width:0}
.ag-plugin-md-p{margin:0;white-space:pre-wrap;overflow-wrap:anywhere}
.ag-plugin-md-h{margin:6px 0 2px;font-weight:600;line-height:1.35;color:var(--ag-fg)}
.ag-plugin-md-h1{font-size:17px}
.ag-plugin-md-h2{font-size:15.5px}
.ag-plugin-md-h3{font-size:14px}
.ag-plugin-md-h4,.ag-plugin-md-h5,.ag-plugin-md-h6{font-size:13.5px;color:var(--ag-fg-secondary)}
.ag-plugin-md-list{margin:0;padding-left:20px;display:flex;flex-direction:column;gap:4px}
.ag-plugin-md-list li{overflow-wrap:anywhere}
.ag-plugin-md-quote{margin:2px 0;padding:4px 12px;border-left:2.5px solid var(--ag-border-strong);color:var(--ag-fg-secondary);display:flex;flex-direction:column;gap:4px}
.ag-plugin-md-hr{border:0;border-top:1px solid var(--ag-border);margin:6px 0}
.ag-plugin-md-code-inline{font-size:0.9em;padding:1px 5px;border-radius:5px;background:var(--ag-surface-subtle);border:1px solid var(--ag-border);overflow-wrap:anywhere}
.ag-plugin-md-link{color:var(--ag-busy-fg);text-decoration:underline;text-underline-offset:2px;overflow-wrap:anywhere}
.ag-plugin-md-link:hover{opacity:0.82}
.ag-plugin-md-code-block{border-radius:10px;border:1px solid var(--ag-border);background:var(--ag-card);overflow:hidden}
.ag-plugin-md-code-lang{padding:4px 10px;font-size:11px;color:var(--ag-muted);border-bottom:1px solid var(--ag-border);background:var(--ag-surface-subtle)}
.ag-plugin-md-pre{margin:0;padding:10px 12px;overflow-x:auto;font-size:12px;line-height:1.55;color:var(--ag-fg-secondary);white-space:pre}
.ag-plugin-md-table-wrap{overflow-x:auto;border:1px solid var(--ag-border);border-radius:9px}
.ag-plugin-md-table{width:100%;border-collapse:collapse;font-size:12.5px;line-height:1.45}
.ag-plugin-md-table th,.ag-plugin-md-table td{padding:6px 10px;border-bottom:1px solid var(--ag-border);border-right:1px solid var(--ag-border);text-align:left;vertical-align:top}
.ag-plugin-md-table th:last-child,.ag-plugin-md-table td:last-child{border-right:0}
.ag-plugin-md-table tr:last-child td{border-bottom:0}
.ag-plugin-md-table th{font-weight:600;background:var(--ag-surface-subtle);color:var(--ag-fg)}
.ag-plugin-trace-static{display:flex;align-items:center;gap:8px;padding:4px 8px;margin:0 -8px;font-size:12.5px;color:var(--ag-muted)}
.ag-plugin-trace-dot{width:12px;font-size:9px;text-align:center;flex-shrink:0;opacity:0.55;display:inline-block}
.ag-plugin-trace-group{display:flex;flex-direction:column}
.ag-plugin-trace-group-list{margin:4px 0 6px 14px;padding-left:10px;border-left:1px solid var(--ag-border);display:flex;flex-direction:column;gap:4px}
.ag-plugin-prose-note{padding:9px 12px;border-radius:10px;background:var(--ag-card);border:1px solid var(--ag-border);font-size:12.5px;line-height:1.6;color:var(--ag-fg-secondary);max-height:320px;overflow:auto;overscroll-behavior:contain}
.ag-plugin-diff-line{display:block;padding:0 4px;margin:0 -4px;border-radius:3px}
.ag-plugin-diff-line[data-diff="add"]{background:var(--ag-ok-bg);color:var(--ag-ok-fg)}
.ag-plugin-diff-line[data-diff="del"]{background:var(--ag-err-bg);color:var(--ag-err-fg)}
.ag-plugin-diff-line[data-diff="hunk"]{color:var(--ag-busy-fg);font-weight:500}

`;
