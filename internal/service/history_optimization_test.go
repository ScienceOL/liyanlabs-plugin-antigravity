package service

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/scienceol/liyanlabs-plugin-antigravity/internal/daemon"
)

func TestConvertGenericStepRichTypesAndHiddenFiltering(t *testing.T) {
	exitCode := 0
	steps := []daemon.TrajectoryStep{
		{
			Type:   "CORTEX_STEP_TYPE_USER_INPUT",
			Status: "CORTEX_STEP_STATUS_DONE",
			UserInput: &daemon.StepUserInput{
				Items: []daemon.PromptPart{{Text: "Inspect and test repo"}},
			},
		},
		{
			Type:   "CORTEX_STEP_TYPE_PLANNER_RESPONSE",
			Status: "CORTEX_STEP_STATUS_DONE",
			PlannerResponse: &daemon.StepPlannerResponse{
				ToolCalls: []daemon.PlannerToolCall{{ID: "tc-1", Name: "run_command"}},
			},
		},
		{
			Type:   "CORTEX_STEP_TYPE_GENERIC",
			Status: "CORTEX_STEP_STATUS_DONE",
			Generic: &daemon.StepGeneric{
				Result: &struct {
					StepRenderInfo *daemon.StepRenderInfo `json:"stepRenderInfo,omitempty"`
					Output         string                 `json:"output,omitempty"`
					Result         any                    `json:"result,omitempty"`
				}{
					StepRenderInfo: &daemon.StepRenderInfo{Hidden: true},
				},
			},
		},
		{
			Type:   "CORTEX_STEP_TYPE_GENERIC",
			Status: "CORTEX_STEP_STATUS_DONE",
			Generic: &daemon.StepGeneric{
				Result: &struct {
					StepRenderInfo *daemon.StepRenderInfo `json:"stepRenderInfo,omitempty"`
					Output         string                 `json:"output,omitempty"`
					Result         any                    `json:"result,omitempty"`
				}{
					StepRenderInfo: &daemon.StepRenderInfo{
						TitlePrefix: "Read",
						TitleParts: []daemon.StepRenderTitlePart{
							{File: &daemon.StepRenderTitleFile{URI: "file:///F:/repo/app.go", StartLine: 10, EndLine: 45}},
						},
					},
				},
			},
		},
		{
			Type:   "CORTEX_STEP_TYPE_GENERIC",
			Status: "CORTEX_STEP_STATUS_DONE",
			Generic: &daemon.StepGeneric{
				Result: &struct {
					StepRenderInfo *daemon.StepRenderInfo `json:"stepRenderInfo,omitempty"`
					Output         string                 `json:"output,omitempty"`
					Result         any                    `json:"result,omitempty"`
				}{
					StepRenderInfo: &daemon.StepRenderInfo{
						ContentBlocks: []daemon.StepRenderContentBlock{
							{Terminal: &daemon.StepRenderTerminalBlock{
								Command:  "@'\ngo test ./...\n'@",
								CWD:      "F:/repo",
								ExitCode: &exitCode,
								Output:   "ok",
							}},
						},
					},
				},
			},
		},
		{
			Type:   "CORTEX_STEP_TYPE_GENERIC",
			Status: "CORTEX_STEP_STATUS_DONE",
			Generic: &daemon.StepGeneric{
				Result: &struct {
					StepRenderInfo *daemon.StepRenderInfo `json:"stepRenderInfo,omitempty"`
					Output         string                 `json:"output,omitempty"`
					Result         any                    `json:"result,omitempty"`
				}{
					StepRenderInfo: &daemon.StepRenderInfo{
						AggregationKey: "web",
						TitleParts:     []daemon.StepRenderTitlePart{{Text: "golang slices"}},
					},
				},
			},
		},
		{
			Type:   "CORTEX_STEP_TYPE_GENERIC",
			Status: "CORTEX_STEP_STATUS_DONE",
			Generic: &daemon.StepGeneric{
				Result: &struct {
					StepRenderInfo *daemon.StepRenderInfo `json:"stepRenderInfo,omitempty"`
					Output         string                 `json:"output,omitempty"`
					Result         any                    `json:"result,omitempty"`
				}{
					StepRenderInfo: &daemon.StepRenderInfo{
						TitleParts: []daemon.StepRenderTitlePart{
							{Agent: &daemon.StepRenderTitleAgent{Title: "Code Review", Subtitle: "Checking diff"}},
						},
					},
				},
			},
		},
	}

	turns, _, _ := ConvertTrajectorySteps(steps, "")
	if len(turns) != 1 {
		t.Fatalf("expected 1 turn, got %d", len(turns))
	}
	items := turns[0].Items
	// Expected: user_message, file_view, command, web_search, subagent (no Planned tools, no hidden step)
	if len(items) != 5 {
		t.Fatalf("expected 5 items (filtered hidden + planned tools), got %d: %+v", len(items), items)
	}
	if items[1].Kind != "file_view" || items[1].Title != "app.go" || items[1].Summary != "L10-L45" {
		t.Fatalf("unexpected file_view item: %+v", items[1])
	}
	if items[2].Kind != "command" || items[2].Title != "go test ./..." {
		t.Fatalf("expected here-string opener skipped in command title, got %+v", items[2])
	}
	if items[3].Kind != "web_search" || items[3].Query != "golang slices" {
		t.Fatalf("unexpected web_search item: %+v", items[3])
	}
	if items[4].Kind != "subagent" || items[4].Title != "Code Review" {
		t.Fatalf("unexpected subagent item: %+v", items[4])
	}
}

func TestBoundThreadReadDTOPreservesRecentProseAndUpdatesTurnOffset(t *testing.T) {
	longProse := strings.Repeat("完整的中文总结内容用于验证不被截断。", 180)
	turns := make([]ThreadTurnDTO, 0, 30)
	for i := 0; i < 30; i++ {
		turns = append(turns, ThreadTurnDTO{
			ID:     "turn",
			Index:  i,
			Status: "completed",
			Items: []ThreadItemDTO{
				{ID: "u", Kind: "user_message", Text: "Question"},
				{ID: "c", Kind: "command", Command: "go test", Output: strings.Repeat("verbose log\n", 1500)},
				{ID: "a", Kind: "assistant_message", Text: longProse},
			},
		})
	}
	dto := BoundThreadReadDTO(ThreadReadDTO{
		Thread:     ThreadSummaryDTO{ID: "conv-1", Title: "Test"},
		Turns:      turns,
		TotalTurns: 30,
		TurnOffset: 0,
		HasMore:    false,
	})
	raw, err := json.Marshal(dto)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if len(raw) > MaxPayloadBytes {
		t.Fatalf("expected bounded payload <= %d, got %d", MaxPayloadBytes, len(raw))
	}
	if !utf8.Valid(raw) {
		t.Fatalf("bounded payload produced invalid UTF-8")
	}
	if !dto.HasMore || dto.TurnOffset == 0 {
		t.Fatalf("expected oldest turns dropped with updated turnOffset > 0 and hasMore=true, got offset=%d hasMore=%v", dto.TurnOffset, dto.HasMore)
	}
	if dto.TurnOffset+len(dto.Turns) != 30 {
		t.Fatalf("turnOffset (%d) + len(turns) (%d) must equal 30", dto.TurnOffset, len(dto.Turns))
	}
	lastTurn := dto.Turns[len(dto.Turns)-1]
	lastMsg := lastTurn.Items[len(lastTurn.Items)-1]
	if lastMsg.Text != longProse {
		t.Fatalf("expected newest assistant prose preserved intact (%d bytes), got %d bytes", len(longProse), len(lastMsg.Text))
	}
}

func TestResolvePlaceholderModelDisplayName(t *testing.T) {
	cache := newModelDisplayCache()
	cache.put("home-1", []ModelInfoDTO{
		{ID: "MODEL_PLACEHOLDER_M437", DisplayName: "Gemini Neon (Extra High)"},
	})
	lookup, ok := cache.get("home-1")
	if !ok {
		t.Fatalf("expected cached lookup")
	}
	if got := resolvePlaceholderModel("MODEL_PLACEHOLDER_M437", lookup); got != "Gemini Neon (Extra High)" {
		t.Fatalf("expected display name, got %q", got)
	}
	if got := resolvePlaceholderModel("gemini-2.5-pro", lookup); got != "gemini-2.5-pro" {
		t.Fatalf("non-placeholder model should pass through, got %q", got)
	}
}
