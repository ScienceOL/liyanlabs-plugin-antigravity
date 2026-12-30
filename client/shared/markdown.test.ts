import { describe, expect, it } from "vitest";
import { parseInlineMarkdown, parseMarkdown, sanitizeMarkdownUrl } from "./markdown";
import {
  extractToolArgumentPreview,
  formatTraceGroupSummary,
  groupTurnItems,
  summarizeTraceGroupCounts,
} from "./traceGroup";
import { labels } from "./translations";

describe("markdown parser", () => {
  it("parses headings, fenced code blocks, lists, quotes, tables, and CJK prose", () => {
    const src = [
      "## 修复总结",
      "",
      "已完成 **历史对话** 的 `tail-offset` 分页与 [链接](https://example.com/docs) 渲染。",
      "",
      "```ts",
      "const count = 42;",
      "```",
      "",
      "- 第一项 *斜体* 与 ~~删除线~~",
      "- 第二项",
      "",
      "> 引用说明",
      "",
      "| 项目 | 状态 |",
      "| --- | --- |",
      "| Codex | Done |",
      "",
      "---",
    ].join("\n");

    const blocks = parseMarkdown(src);
    expect(blocks.map((b) => b.type)).toEqual([
      "heading",
      "paragraph",
      "code",
      "list",
      "blockquote",
      "table",
      "hr",
    ]);
    const code = blocks[2];
    expect(code?.type).toBe("code");
    if (code?.type === "code") {
      expect(code.language).toBe("ts");
      expect(code.code).toBe("const count = 42;");
    }
    const table = blocks[5];
    expect(table?.type).toBe("table");
    if (table?.type === "table") {
      expect(table.headers).toHaveLength(2);
      expect(table.rows).toHaveLength(1);
    }
  });

  it("rejects unsafe link schemes while preserving link label text", () => {
    expect(sanitizeMarkdownUrl("javascript:alert(1)")).toBeNull();
    expect(sanitizeMarkdownUrl("data:text/html,<script>")).toBeNull();
    expect(sanitizeMarkdownUrl("https://liyanlabs.com")).toBe(
      "https://liyanlabs.com",
    );

    const inlines = parseInlineMarkdown("[click](javascript:alert(1))");
    expect(inlines).toEqual([{ type: "text", text: "click" }]);
  });
});

describe("trace grouping and argument preview", () => {
  it("groups 4+ consecutive trace items between primary messages", () => {
    const items = [
      { id: "u1", stepIndex: 0, kind: "user_message" as const, text: "Hi" },
      { id: "r1", stepIndex: 1, kind: "reasoning" as const, summary: "Think" },
      { id: "c1", stepIndex: 2, kind: "command" as const, command: "go test ./..." },
      { id: "f1", stepIndex: 3, kind: "file_view" as const, filePath: "/repo/a.go" },
      { id: "w1", stepIndex: 4, kind: "web_search" as const, query: "go slices" },
      { id: "s1", stepIndex: 5, kind: "subagent" as const, title: "Audit" },
      { id: "t1", stepIndex: 6, kind: "tool" as const, title: "mcp.lookup" },
      { id: "a1", stepIndex: 7, kind: "assistant_message" as const, text: "Done." },
    ];
    const segments = groupTurnItems(items);
    expect(segments).toHaveLength(3);
    expect(segments[0]?.kind).toBe("item");
    expect(segments[1]?.kind).toBe("trace_group");
    if (segments[1]?.kind === "trace_group") {
      expect(segments[1].items).toHaveLength(6);
      expect(summarizeTraceGroupCounts(segments[1].items)).toEqual({
        commands: 1,
        files: 1,
        tools: 1,
        reasoning: 1,
        webSearches: 1,
        subagents: 1,
      });
      const summary = formatTraceGroupSummary(
        segments[1].items,
        labels("en"),
      );
      expect(summary).toContain("1 commands");
      expect(summary).toContain("1 files");
      expect(summary).toContain("1 searches");
      expect(summary).toContain("1 subagents");
    }
    expect(segments[2]?.kind).toBe("item");
  });

  it("extracts concise tool argument previews", () => {
    expect(
      extractToolArgumentPreview({ path: "internal/service/bounds.go" }),
    ).toBe("internal/service/bounds.go");
    expect(extractToolArgumentPreview('{"query":"antigravity cascade"}')).toBe(
      "antigravity cascade",
    );
  });
});
