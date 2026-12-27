package service

import (
	"encoding/json"
	"strconv"
	"unicode/utf8"
)

const MaxPayloadBytes = 220 << 10

func BoundThreadReadDTO(dto ThreadReadDTO) ThreadReadDTO {
	if encodedSize(dto) <= MaxPayloadBytes {
		return dto
	}
	shrinkTurns(&dto, 2048, 1024, 512)
	if encodedSize(dto) <= MaxPayloadBytes {
		return dto
	}
	for len(dto.Turns) > 1 && encodedSize(dto) > MaxPayloadBytes {
		dto.Turns = dto.Turns[1:]
		dto.TurnOffset++
		dto.HasMore = true
	}
	if encodedSize(dto) <= MaxPayloadBytes {
		return dto
	}
	shrinkTurns(&dto, 512, 256, 0)
	for idx := range dto.PendingApprovals {
		dto.PendingApprovals[idx].Diff = shrinkText(dto.PendingApprovals[idx].Diff, 2048)
		dto.PendingApprovals[idx].Summary = shrinkText(dto.PendingApprovals[idx].Summary, 512)
	}
	if encodedSize(dto) <= MaxPayloadBytes || len(dto.Turns) == 0 {
		return dto
	}
	items := dto.Turns[0].Items
	for len(items) > 2 && encodedSize(dto) > MaxPayloadBytes {
		dropCount := max(1, len(items)/4)
		if len(items)-dropCount < 2 {
			dropCount = len(items) - 2
		}
		trimmed := make([]ThreadItemDTO, 0, len(items)-dropCount)
		trimmed = append(trimmed, items[0])
		trimmed = append(trimmed, items[1+dropCount:]...)
		items = trimmed
		dto.Turns[0].Items = items
		dto.HasMore = true
	}
	if encodedSize(dto) > MaxPayloadBytes {
		shrinkTurns(&dto, 256, 128, 0)
	}
	return dto
}

func shrinkTurns(dto *ThreadReadDTO, textLimit int, detailLimit int, argsLimit int) {
	for turnIdx := range dto.Turns {
		for itemIdx := range dto.Turns[turnIdx].Items {
			item := &dto.Turns[turnIdx].Items[itemIdx]
			item.Text = shrinkText(item.Text, textLimit)
			item.Summary = shrinkText(item.Summary, detailLimit)
			item.Output = shrinkText(item.Output, detailLimit)
			item.Diff = shrinkText(item.Diff, detailLimit)
			item.Command = shrinkText(item.Command, detailLimit)
			item.Result = nil
			if argsLimit <= 0 || (item.Arguments != nil && encodedSize(item.Arguments) > argsLimit) {
				item.Arguments = nil
			}
		}
	}
}

func BoundTurnPollDTO(dto TurnPollDTO) TurnPollDTO {
	if encodedSize(dto) <= MaxPayloadBytes {
		return dto
	}
	truncatedFlag := true
	// Drop trailing cursor batches atomically so all PollEventDTOs sharing one
	// StreamEvent cursor are either delivered together or deferred together.
	for len(dto.Events) > 0 && encodedSize(dto) > MaxPayloadBytes {
		lastCursor := dto.Events[len(dto.Events)-1].Cursor
		cut := len(dto.Events) - 1
		for cut > 0 && dto.Events[cut-1].Cursor == lastCursor {
			cut--
		}
		if cut == 0 {
			// Only one cursor batch remains; shrink items in-place instead of
			// splitting this cursor batch silently.
			break
		}
		dto.Events = dto.Events[:cut]
		dto.Truncated = &truncatedFlag
		dto.Cursor = dto.Events[len(dto.Events)-1].Cursor
	}
	if encodedSize(dto) > MaxPayloadBytes && len(dto.Events) > 0 {
		for idx := range dto.Events {
			dto.Events[idx].Text = shrinkText(dto.Events[idx].Text, 4096)
			if dto.Events[idx].Item != nil {
				dto.Events[idx].Item.Text = shrinkText(dto.Events[idx].Item.Text, 2048)
				dto.Events[idx].Item.Output = shrinkText(dto.Events[idx].Item.Output, 2048)
				dto.Events[idx].Item.Diff = shrinkText(dto.Events[idx].Item.Diff, 2048)
				dto.Events[idx].Item.Arguments = nil
				dto.Events[idx].Item.Result = nil
			}
		}
		dto.Truncated = &truncatedFlag
	}
	if encodedSize(dto) > MaxPayloadBytes && len(dto.Events) > 1 {
		// Single cursor batch still exceeded budget even after shrinking; drop
		// tail items and flag NeedsRefresh so the client reconciles via thread.read.
		for len(dto.Events) > 1 && encodedSize(dto) > MaxPayloadBytes {
			dto.Events = dto.Events[:len(dto.Events)-1]
			dto.Truncated = &truncatedFlag
			dto.NeedsRefresh = true
		}
	}
	if encodedSize(dto) > MaxPayloadBytes {
		for idx := range dto.PendingApprovals {
			dto.PendingApprovals[idx].Diff = shrinkText(dto.PendingApprovals[idx].Diff, 2048)
			dto.PendingApprovals[idx].Summary = shrinkText(dto.PendingApprovals[idx].Summary, 512)
		}
	}
	return dto
}

func BoundThreadsListDTO(dto ThreadsListDTO, offset int) ThreadsListDTO {
	if encodedSize(dto) <= MaxPayloadBytes {
		return dto
	}
	for idx := range dto.Items {
		dto.Items[idx].Title = shrinkText(dto.Items[idx].Title, 160)
		dto.Items[idx].Preview = shrinkText(dto.Items[idx].Preview, 160)
	}
	if encodedSize(dto) <= MaxPayloadBytes {
		return dto
	}
	for len(dto.Items) > 1 && encodedSize(dto) > MaxPayloadBytes {
		dto.Items = dto.Items[:len(dto.Items)-1]
	}
	if offset+len(dto.Items) < dto.Total {
		dto.NextCursor = strconv.Itoa(offset + len(dto.Items))
	}
	return dto
}

func encodedSize(value any) int {
	raw, err := json.Marshal(value)
	if err != nil {
		return 0
	}
	return len(raw)
}

func shrinkText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n...[truncated]"
}
