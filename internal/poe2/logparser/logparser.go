// Package logparser parses Path of Exile 2 Client.txt lines into typed domain.LogEvent values.
// Supports both standard @From/@To whispers and PoE2 early-access variations.
package logparser

import (
	"regexp"
	"strings"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

var (
	rePrefix = regexp.MustCompile(`^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \d+ \[INFO Client \d+\] (.*)$`)
	reZone   = regexp.MustCompile(`^:\s*You have entered (.+?)\.\s*$`)
	reWhisp  = regexp.MustCompile(`^@(From|To)\s+(?:<[^>]+>\s*)?([^:]+):\s*(.*)$`)
	reTrade1 = regexp.MustCompile(`(?i)Hi, (?:I would|I'd) like to buy your (.+?) listed for (.+?) in ([^(]+?)(?:\s*\(stash tab "([^"]*)"(?:; position: ([^)]+))?\))?(?:\s*$|\s)`)
)

// ParseLine parses a single UTF-8 line from Client.txt.
// Returns (event, true) when the line matches a tracked event, or (zero, false) to ignore quickly.
func ParseLine(line string) (domain.LogEvent, bool) {
	line = strings.TrimRight(line, "\r\n")
	// Fast-path prefilter before running any regexes.
	if !strings.Contains(line, "[INFO Client") {
		return domain.LogEvent{}, false
	}
	if !strings.Contains(line, "You have entered") &&
		!strings.Contains(line, "@From ") &&
		!strings.Contains(line, "@To ") &&
		!strings.Contains(line, "like to buy your ") {
		return domain.LogEvent{}, false
	}

	pm := rePrefix.FindStringSubmatch(line)
	if pm == nil {
		return domain.LogEvent{}, false
	}
	ts, _ := time.ParseInLocation("2006/01/02 15:04:05", pm[1], time.Local)
	msg := pm[2]

	// 1. Zone entered.
	if zm := reZone.FindStringSubmatch(msg); zm != nil {
		return domain.LogEvent{
			Timestamp: ts,
			Kind:      domain.EventZoneEntered,
			ZoneName:  strings.TrimSpace(zm[1]),
			Message:   msg,
			RawLine:   line,
		}, true
	}

	// 2. Standard @From / @To whisper (optionally trade whisper).
	if wm := reWhisp.FindStringSubmatch(msg); wm != nil {
		dir := domain.DirIncoming
		if wm[1] == "To" {
			dir = domain.DirOutgoing
		}
		ev := domain.LogEvent{
			Timestamp:  ts,
			Kind:       domain.EventChatWhisper,
			Direction:  dir,
			PlayerName: strings.TrimSpace(wm[2]),
			Message:    strings.TrimSpace(wm[3]),
			RawLine:    line,
		}
		if tm := reTrade1.FindStringSubmatch(ev.Message); tm != nil {
			ev.Kind = domain.EventTradeWhisper
			ev.ItemName = strings.TrimSpace(tm[1])
			ev.PriceText = strings.TrimSpace(tm[2])
			ev.League = strings.TrimSpace(tm[3])
			ev.TabInfo = strings.TrimSpace(tm[4])
		}
		return ev, true
	}

	// 3. PoE2 EA quirk fallback: trade whisper without "@From " prefix ("@Player: Hi, I would like to buy...").
	if strings.HasPrefix(msg, "@") && strings.Contains(msg, ":") {
		head, body, ok := strings.Cut(strings.TrimPrefix(msg, "@"), ":")
		if ok {
			body = strings.TrimSpace(body)
			if tm := reTrade1.FindStringSubmatch(body); tm != nil {
				return domain.LogEvent{
					Timestamp:  ts,
					Kind:       domain.EventTradeWhisper,
					Direction:  domain.DirIncoming,
					PlayerName: strings.TrimSpace(head),
					ItemName:   strings.TrimSpace(tm[1]),
					PriceText:  strings.TrimSpace(tm[2]),
					League:     strings.TrimSpace(tm[3]),
					TabInfo:    strings.TrimSpace(tm[4]),
					Message:    body,
					RawLine:    line,
				}, true
			}
		}
	}

	return domain.LogEvent{}, false
}
