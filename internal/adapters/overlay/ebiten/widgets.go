package ebiten

import (
	"fmt"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/mapcheck"
	"github.com/gofman5/poe2-luxury-helper/internal/poe2/valuation"
)

func (h *OverlayHost) renderWidget(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) (rectF, bool) {
	switch l.ID {
	case domain.WidgetEconomyBar:
		return h.drawEconomyBar(screen, l, snap, mx, my), true
	case domain.WidgetPriceCheck:
		if snap.PriceResult == nil {
			return rectF{}, false
		}
		return h.drawPriceCheck(screen, l, snap, mx, my), true
	case domain.WidgetMapCheck:
		if snap.MapReport == nil {
			return rectF{}, false
		}
		return h.drawMapCheck(screen, l, snap, mx, my), true
	case domain.WidgetTradeWhisper:
		return h.drawTradeWhispers(screen, l, snap, mx, my), true
	case domain.WidgetLiveFeed:
		return h.drawLiveFeed(screen, l, snap, mx, my), true
	case domain.WidgetStopwatch:
		return h.drawStopwatch(screen, l, snap, mx, my), true
	case domain.WidgetStashRegex:
		return h.drawStashRegex(screen, l, snap, mx, my), true
	case domain.WidgetChatCommands:
		return h.drawChatCommands(screen, l, snap, mx, my), true
	case domain.WidgetCheatSheet:
		return h.drawCheatSheet(screen, l, snap, mx, my), true
	case domain.WidgetHub:
		return h.drawWidgetHub(screen, l, snap, mx, my), true
	case domain.WidgetSettings:
		return h.drawSettings(screen, l, snap, mx, my), true
	default:
		return rectF{}, false
	}
}

func (h *OverlayHost) drawEconomyBar(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(348)
	hh := t.S(30)
	r := rectF{X: l.X, Y: l.Y, W: w, H: hh}
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, t.BgCard, false)
	vector.FillRect(screen, r.X, r.Y, r.W, 1.5, t.AccentGold, false)
	vector.StrokeRect(screen, r.X, r.Y, r.W, r.H, 1, t.BorderDim, false)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(68), H: r.H}})

	rates := valuation.DefaultRates()
	if snap.Economy != nil {
		rates = valuation.NormalizeRates(snap.Economy.Rates)
	}
	label := fmt.Sprintf("div %.0f ex · %.1f c · %s",
		rates.ExaltPerDivine, rates.ChaosPerDivine, truncate(snap.League, 14))
	drawText(screen, t.FontMono, label, float64(r.X+t.S(10)), float64(r.Y+t.S(8)), t.TextPrimary)

	dotColor := t.TextSuccess
	for _, rl := range snap.RateLimits {
		if rl.Throttled {
			dotColor = t.TextDanger
			break
		}
	}
	vector.FillCircle(screen, r.X+r.W-t.S(56), r.Y+hh/2, 3.5, dotColor, true)
	drawButton(screen, t, rectF{X: r.X + r.W - t.S(46), Y: r.Y + t.S(4), W: t.S(40), H: hh - t.S(8)}, "Menu", mx, my, h.isVisible(domain.WidgetHub), func() {
		h.ToggleHub()
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawPriceCheck(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	res := snap.PriceResult
	item := res.Item
	w := t.S(430)
	hdrH := t.S(32)
	rowH := t.S(23)
	modsShown := min(len(item.Mods), 8)
	listingsShown := min(len(res.Listings), 6)
	height := hdrH + t.S(114) + float32(modsShown)*rowH + t.S(38)
	if item.Weapon != nil || item.Armour != nil || item.Waystone != nil {
		height += t.S(18)
	}
	if len(res.Listings) > 0 {
		height += t.S(22) + float32(listingsShown)*t.S(21)
	} else if res.LoadingLive || res.ErrorText != "" {
		height += t.S(26)
	}

	r := rectF{X: l.X, Y: l.Y, W: w, H: height}
	accent := t.RarityColor(item.Rarity)
	drawCard(screen, t, r, accent)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(78), H: hdrH}})

	drawText(screen, t.FontTitle, truncate(item.DisplayName(), 34), float64(r.X+t.S(10)), float64(r.Y+t.S(7)), accent)
	pinLabel := "Pin"
	if l.Pinned {
		pinLabel = "Pinned"
	}
	drawButton(screen, t, rectF{X: r.X + w - t.S(72), Y: r.Y + t.S(6), W: t.S(44), H: hdrH - t.S(12)}, pinLabel, mx, my, l.Pinned, func() {
		h.togglePin(l.ID)
	}, &h.hits)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	y := r.Y + hdrH + t.S(7)
	metaParts := []string{string(item.Rarity), string(item.Class)}
	if item.ItemLevel > 0 {
		metaParts = append(metaParts, fmt.Sprintf("iLvl %d", item.ItemLevel))
	}
	if item.Quality > 0 {
		metaParts = append(metaParts, fmt.Sprintf("Q+%d%%", item.Quality))
	}
	if item.Corrupted {
		metaParts = append(metaParts, "CORRUPTED")
	}
	drawText(screen, t.FontSmall, strings.Join(metaParts, " · "), float64(r.X+t.S(10)), float64(y), t.TextMuted)
	y += t.S(17)

	if item.Weapon != nil && item.Weapon.TotalDPS > 0 {
		dpsLine := fmt.Sprintf("DPS %.0f (p%.0f / e%.0f) · APS %.2f · Crit %.1f%%",
			item.Weapon.TotalDPS, item.Weapon.PhysDPS, item.Weapon.ElemDPS, item.Weapon.AttacksPer, item.Weapon.CritChance)
		drawText(screen, t.FontMono, dpsLine, float64(r.X+t.S(10)), float64(y), t.AccentCyan)
		y += t.S(18)
	} else if item.Armour != nil && (item.Armour.Armour > 0 || item.Armour.Evasion > 0 || item.Armour.EnergyShield > 0 || item.Armour.Spirit > 0) {
		var parts []string
		if item.Armour.Armour > 0 {
			parts = append(parts, fmt.Sprintf("AR %d", item.Armour.Armour))
		}
		if item.Armour.Evasion > 0 {
			parts = append(parts, fmt.Sprintf("EV %d", item.Armour.Evasion))
		}
		if item.Armour.EnergyShield > 0 {
			parts = append(parts, fmt.Sprintf("ES %d", item.Armour.EnergyShield))
		}
		if item.Armour.Spirit > 0 {
			parts = append(parts, fmt.Sprintf("Spirit %d", item.Armour.Spirit))
		}
		drawText(screen, t.FontMono, strings.Join(parts, " · "), float64(r.X+t.S(10)), float64(y), t.AccentCyan)
		y += t.S(18)
	} else if item.Waystone != nil && item.Waystone.Tier > 0 {
		ws := fmt.Sprintf("T%d · Drop +%d%% · Rarity +%d%% · Pack +%d%%",
			item.Waystone.Tier, item.Waystone.DropChancePct, item.Waystone.ItemRarityPct, item.Waystone.PackSizePct)
		drawText(screen, t.FontMono, ws, float64(r.X+t.S(10)), float64(y), t.AccentGold)
		y += t.S(18)
	}

	// Clean Codex summary box.
	boxH := t.S(46)
	vector.FillRect(screen, r.X+t.S(8), y, w-t.S(16), boxH, t.BgRowAlt, false)
	vector.StrokeRect(screen, r.X+t.S(8), y, w-t.S(16), boxH, 1, t.BorderDim, false)
	if res.Stats != nil {
		headline := valuation.FormatPrice(res.Stats.Median, res.Stats.Currency)
		drawText(screen, t.FontTitle, headline, float64(r.X+t.S(16)), float64(y+t.S(6)), t.AccentGold)
		rng := fmt.Sprintf("p25 %s · p75 %s · n=%d (%s)",
			valuation.FormatPrice(res.Stats.P25, res.Stats.Currency),
			valuation.FormatPrice(res.Stats.P75, res.Stats.Currency),
			res.Stats.Count, res.Stats.Confidence)
		drawText(screen, t.FontSmall, rng, float64(r.X+t.S(16)), float64(y+t.S(27)), t.TextMuted)
		if res.Stats.PriceFixAlert {
			drawText(screen, t.FontSmall, "PRICE-FIX?", float64(r.X+w-t.S(86)), float64(y+t.S(7)), t.TextDanger)
		}
	} else if res.LocalMatch != nil {
		lm := res.LocalMatch
		unit := "ex"
		val := lm.ExaltValue
		if lm.DivineValue >= 0.85 {
			unit = "div"
			val = lm.DivineValue
		}
		drawText(screen, t.FontTitle, valuation.FormatPrice(val, unit), float64(r.X+t.S(16)), float64(y+t.S(6)), t.AccentGold)
		deltaCol := t.TextSuccess
		if lm.Change24h < 0 {
			deltaCol = t.TextDanger
		}
		drawText(screen, t.FontSmall, fmt.Sprintf("%s · %.1f%% 24h", lm.Source, lm.Change24h), float64(r.X+t.S(16)), float64(y+t.S(27)), deltaCol)
		drawSparkline(screen, lm.Sparkline, rectF{X: r.X + w - t.S(118), Y: y + t.S(8), W: t.S(98), H: boxH - t.S(16)}, deltaCol)
	} else if res.LoadingLive {
		drawText(screen, t.FontBody, "Searching trade2…", float64(r.X+t.S(16)), float64(y+t.S(14)), t.TextMuted)
	} else {
		drawText(screen, t.FontBody, "Toggle mods & click Search", float64(r.X+t.S(16)), float64(y+t.S(14)), t.TextMuted)
	}
	y += boxH + t.S(8)

	// Interactive modifier checkboxes.
	for i := range modsShown {
		m := item.Mods[i]
		rowR := rectF{X: r.X + t.S(8), Y: y, W: w - t.S(16), H: rowH - 2}
		if i%2 == 1 {
			vector.FillRect(screen, rowR.X, rowR.Y, rowR.W, rowR.H, t.BgRow, false)
		}
		sel := h.isModSelected(i, m.Selected)
		chkLabel := " "
		if sel {
			chkLabel = "x"
		}
		idx := i
		drawButton(screen, t, rectF{X: rowR.X + 2, Y: rowR.Y + 2, W: t.S(20), H: rowR.H - 4}, chkLabel, mx, my, sel, func() {
			h.toggleMod(idx, m.Selected)
		}, &h.hits)

		tag := ""
		if m.Tier > 0 {
			prefix := "T"
			switch m.Affix {
			case domain.AffixPrefix:
				prefix = "P"
			case domain.AffixSuffix:
				prefix = "S"
			}
			tag = fmt.Sprintf("%s%d ", prefix, m.Tier)
		}
		txtCol := t.TextPrimary
		if m.StatID == "" {
			txtCol = t.TextMuted
		} else if m.Tier == 1 {
			txtCol = t.AccentGold
		}
		drawText(screen, t.FontSmall, truncate(tag+m.RawText, 48), float64(rowR.X+t.S(28)), float64(rowR.Y+t.S(4)), txtCol)
		if m.HasRange {
			barCol := t.AccentCyan
			if m.RollPercent >= 90 {
				barCol = t.AccentGold
			}
			drawProgressBar(screen, rectF{X: rowR.X + rowR.W - t.S(44), Y: rowR.Y + rowR.H/2 - 3, W: t.S(40), H: 5}, m.RollPercent, t.BgHeader, barCol)
		}
		y += rowH
	}

	// Single clean action row.
	y += t.S(5)
	btnH := t.S(24)
	status := h.effectiveStatus(snap)
	gap := t.S(6)
	x := r.X + t.S(8)
	drawButton(screen, t, rectF{X: x, Y: y, W: t.S(76), H: btnH}, status, mx, my, true, func() {
		h.cycleStatus()
	}, &h.hits)
	x += t.S(76) + gap
	drawButton(screen, t, rectF{X: x, Y: y, W: t.S(86), H: btnH}, "Search", mx, my, false, func() {
		if h.cb.OnRunLiveSearch != nil {
			cloned := item
			cloned.Mods = append([]domain.ItemMod(nil), item.Mods...)
			for i := range cloned.Mods {
				cloned.Mods[i].Selected = h.isModSelected(i, cloned.Mods[i].Selected)
			}
			h.cb.OnRunLiveSearch(cloned, domain.TradeQueryOptions{
				League:          snap.League,
				StatusOption:    h.effectiveStatus(snap),
				ModRangePercent: 10,
				UseWaystoneTier: item.Class == domain.ClassWaystone,
			})
		}
	}, &h.hits)
	x += t.S(86) + gap
	drawButton(screen, t, rectF{X: x, Y: y, W: t.S(66), H: btnH}, "Trade", mx, my, false, func() {
		if res.SearchURL != "" && h.cb.OnOpenURL != nil {
			h.cb.OnOpenURL(res.SearchURL)
		}
	}, &h.hits)
	x += t.S(66) + gap
	drawButton(screen, t, rectF{X: x, Y: y, W: t.S(68), H: btnH}, "PoE2DB", mx, my, false, func() {
		if res.WikiURL != "" && h.cb.OnOpenURL != nil {
			h.cb.OnOpenURL(res.WikiURL)
		}
	}, &h.hits)
	x += t.S(68) + gap
	drawButton(screen, t, rectF{X: x, Y: y, W: r.X + w - t.S(8) - x, H: btnH}, "Copy", mx, my, false, func() {
		if h.cb.OnCopyText != nil {
			h.cb.OnCopyText(item.LookupKey())
		}
	}, &h.hits)
	y += btnH + t.S(6)

	// Live listing rows.
	if res.LoadingLive {
		drawText(screen, t.FontSmall, "Querying api/trade2 (rate-limit safe)…", float64(r.X+t.S(10)), float64(y+t.S(3)), t.AccentCyan)
	} else if res.ErrorText != "" {
		drawText(screen, t.FontSmall, truncate(res.ErrorText, 58), float64(r.X+t.S(10)), float64(y+t.S(3)), t.TextDanger)
	} else if listingsShown > 0 {
		drawText(screen, t.FontSmall, fmt.Sprintf("Top %d of %d listings", listingsShown, res.TotalFound), float64(r.X+t.S(10)), float64(y+2), t.TextMuted)
		y += t.S(17)
		lH := t.S(21)
		for i := range listingsShown {
			lst := res.Listings[i]
			rowR := rectF{X: r.X + t.S(8), Y: y, W: w - t.S(16), H: lH - 2}
			if i%2 == 0 {
				vector.FillRect(screen, rowR.X, rowR.Y, rowR.W, rowR.H, t.BgRow, false)
			}
			stCol := t.TextSuccess
			if lst.Status == "securable" {
				stCol = t.AccentGold
			} else if lst.Status != "online" {
				stCol = t.TextMuted
			}
			drawText(screen, t.FontMono, valuation.FormatPrice(lst.Price.Value, lst.Price.Currency), float64(rowR.X+t.S(6)), float64(rowR.Y+t.S(3)), t.AccentGold)
			drawText(screen, t.FontSmall, lst.Status, float64(rowR.X+t.S(96)), float64(rowR.Y+t.S(3)), stCol)
			drawText(screen, t.FontSmall, truncate(lst.AccountName, 16), float64(rowR.X+t.S(164)), float64(rowR.Y+t.S(3)), t.TextPrimary)
			drawText(screen, t.FontSmall, shortAge(lst.IndexedAt), float64(rowR.X+rowR.W-t.S(86)), float64(rowR.Y+t.S(3)), t.TextMuted)
			if lst.WhisperText != "" {
				wh := lst.WhisperText
				drawButton(screen, t, rectF{X: rowR.X + rowR.W - t.S(46), Y: rowR.Y + 1, W: t.S(44), H: rowR.H - 2}, "Copy", mx, my, false, func() {
					if h.cb.OnCopyText != nil {
						h.cb.OnCopyText(wh)
					}
				}, &h.hits)
			}
			y += lH
		}
	}
	return r
}

func (h *OverlayHost) drawMapCheck(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	rep := snap.MapReport
	w := t.S(340)
	hdrH := t.S(32)
	modsN := min(len(rep.Mods), 8)
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(62) + float32(modsN)*t.S(20)}
	accent := t.ToneColor(string(rep.Overall))
	drawCard(screen, t, r, accent)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})

	drawText(screen, t.FontTitle, fmt.Sprintf("Waystone T%d · %s", rep.Tier, strings.ToUpper(string(rep.Overall))), float64(r.X+t.S(10)), float64(r.Y+t.S(7)), accent)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	stats := fmt.Sprintf("Drop +%d%% · Rarity +%d%% · Pack +%d%% · D:%d W:%d",
		rep.DropChance, rep.Rarity, rep.PackSize, rep.DangerCount, rep.WarnCount)
	drawText(screen, t.FontSmall, stats, float64(r.X+t.S(10)), float64(r.Y+hdrH+t.S(6)), t.TextMuted)
	y := r.Y + hdrH + t.S(26)
	for i := range modsN {
		m := rep.Mods[i]
		drawText(screen, t.FontSmall, truncate(m.Text, 44), float64(r.X+t.S(10)), float64(y), t.ToneColor(string(m.Severity)))
		y += t.S(20)
	}
	regex := rep.StashRegex
	drawButton(screen, t, rectF{X: r.X + t.S(10), Y: r.Y + r.H - t.S(28), W: w - t.S(20), H: t.S(22)}, "Copy Safe Stash Regex", mx, my, false, func() {
		if h.cb.OnCopyText != nil {
			h.cb.OnCopyText(regex)
		}
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawTradeWhispers(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(340)
	hdrH := t.S(32)
	n := max(1, min(len(snap.Whispers), 5))
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(10) + float32(n)*t.S(44)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "Trade Whispers", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	y := r.Y + hdrH + t.S(6)
	if len(snap.Whispers) == 0 {
		drawText(screen, t.FontSmall, "Listening to Client.txt…", float64(r.X+t.S(10)), float64(y+t.S(10)), t.TextMuted)
		return r
	}
	for i := range min(len(snap.Whispers), 5) {
		wh := snap.Whispers[i]
		vector.FillRect(screen, r.X+t.S(8), y, w-t.S(16), t.S(39), t.BgRow, false)
		drawText(screen, t.FontSmall, truncate(wh.PlayerName+" · "+wh.PriceText, 30), float64(r.X+t.S(14)), float64(y+t.S(4)), t.AccentGold)
		drawText(screen, t.FontSmall, truncate(wh.ItemName, 26), float64(r.X+t.S(14)), float64(y+t.S(20)), t.TextPrimary)
		player := wh.PlayerName
		drawButton(screen, t, rectF{X: r.X + w - t.S(106), Y: y + t.S(9), W: t.S(44), H: t.S(21)}, "Inv", mx, my, false, func() {
			if h.cb.OnExecuteChatCommand != nil {
				h.cb.OnExecuteChatCommand(domain.ChatCommand{Label: "Invite", Command: "/invite " + player})
			}
		}, &h.hits)
		drawButton(screen, t, rectF{X: r.X + w - t.S(56), Y: y + t.S(9), W: t.S(44), H: t.S(21)}, "TY", mx, my, false, func() {
			if h.cb.OnExecuteChatCommand != nil {
				h.cb.OnExecuteChatCommand(domain.ChatCommand{Label: "TY", Command: "@" + player + " ty, gl!"})
			}
		}, &h.hits)
		y += t.S(44)
	}
	return r
}

func (h *OverlayHost) drawLiveFeed(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(330)
	hdrH := t.S(32)
	n := max(1, min(len(snap.LiveMatches), 5))
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(8) + float32(n)*t.S(26)}
	drawCard(screen, t, r, t.AccentCyan)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "Live Search Feed", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)
	y := r.Y + hdrH + t.S(6)
	if len(snap.LiveMatches) == 0 {
		drawText(screen, t.FontSmall, "No active WebSocket matches.", float64(r.X+t.S(10)), float64(y+t.S(4)), t.TextMuted)
		return r
	}
	for i := range min(len(snap.LiveMatches), 5) {
		m := snap.LiveMatches[i]
		txt := fmt.Sprintf("%s · %s", valuation.FormatPrice(m.Listing.Price.Value, m.Listing.Price.Currency), truncate(m.Listing.ItemName, 22))
		drawText(screen, t.FontSmall, txt, float64(r.X+t.S(10)), float64(y+t.S(5)), t.TextPrimary)
		if m.Listing.WhisperText != "" {
			wt := m.Listing.WhisperText
			drawButton(screen, t, rectF{X: r.X + w - t.S(56), Y: y + 2, W: t.S(46), H: t.S(19)}, "Copy", mx, my, false, func() {
				if h.cb.OnCopyText != nil {
					h.cb.OnCopyText(wt)
				}
			}, &h.hits)
		}
		y += t.S(26)
	}
	return r
}

func (h *OverlayHost) drawStopwatch(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(256)
	hdrH := t.S(32)
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(54)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "Zone Timer", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	zone := snap.CurrentZone
	if zone == "" {
		zone = "Waiting for zone…"
	}
	elapsed := h.watchElapsed
	if h.watchRunning {
		elapsed += time.Since(h.watchStarted)
	}
	drawText(screen, t.FontSmall, truncate(zone, 28), float64(r.X+t.S(10)), float64(r.Y+hdrH+t.S(6)), t.TextMuted)
	drawText(screen, t.FontMono, formatDuration(elapsed), float64(r.X+t.S(10)), float64(r.Y+hdrH+t.S(26)), t.TextPrimary)
	label := "Start"
	if h.watchRunning {
		label = "Pause"
	}
	drawButton(screen, t, rectF{X: r.X + t.S(120), Y: r.Y + hdrH + t.S(22), W: t.S(58), H: t.S(22)}, label, mx, my, h.watchRunning, func() {
		if h.watchRunning {
			h.watchElapsed += time.Since(h.watchStarted)
			h.watchRunning = false
		} else {
			h.watchStarted = time.Now()
			h.watchRunning = true
		}
	}, &h.hits)
	drawButton(screen, t, rectF{X: r.X + t.S(184), Y: r.Y + hdrH + t.S(22), W: t.S(58), H: t.S(22)}, "Reset", mx, my, false, func() {
		h.watchRunning = false
		h.watchElapsed = 0
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawStashRegex(screen *ebiten.Image, l domain.WidgetLayout, _ domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(300)
	hdrH := t.S(32)
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(82)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "Stash Regex", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	presets := []struct {
		label string
		regex string
	}{
		{"Safe Waystones", mapcheck.BuildStashRegex(mapcheck.DefaultDangerMods[:6], nil, 0, 0)},
		{"High Rarity+Pack", mapcheck.BuildStashRegex(nil, []string{"rarity", "pack size"}, 0, 60)},
		{"Currency / Unique", `"currency|unique"`},
	}
	y := r.Y + hdrH + t.S(8)
	for _, p := range presets {
		rx := p.regex
		drawButton(screen, t, rectF{X: r.X + t.S(10), Y: y, W: w - t.S(20), H: t.S(21)}, "Copy: "+p.label, mx, my, false, func() {
			if h.cb.OnCopyText != nil {
				h.cb.OnCopyText(rx)
			}
		}, &h.hits)
		y += t.S(24)
	}
	return r
}

func (h *OverlayHost) drawChatCommands(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(240)
	hdrH := t.S(32)
	cmds := snap.ChatCommands
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(12) + float32(len(cmds))*t.S(26)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "Chat Commands", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)
	y := r.Y + hdrH + t.S(8)
	for _, cmd := range cmds {
		c := cmd
		lbl := c.Label
		if c.Hotkey != "" {
			lbl += " [" + c.Hotkey + "]"
		}
		drawButton(screen, t, rectF{X: r.X + t.S(10), Y: y, W: w - t.S(20), H: t.S(22)}, lbl, mx, my, false, func() {
			if h.cb.OnExecuteChatCommand != nil {
				h.cb.OnExecuteChatCommand(c)
			}
		}, &h.hits)
		y += t.S(26)
	}
	return r
}

func (h *OverlayHost) drawCheatSheet(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(380)
	hdrH := t.S(32)
	if len(snap.CheatSheets) == 0 {
		return rectF{}
	}
	idx := h.sheetIdx % len(snap.CheatSheets)
	sheet := snap.CheatSheets[idx]
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(36) + float32(len(sheet.Rows))*t.S(22)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, sheet.Title, float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	tx := r.X + t.S(10)
	tabGap := t.S(6)
	tabW := (w - t.S(20) - tabGap*float32(len(snap.CheatSheets)-1)) / float32(len(snap.CheatSheets))
	for i, s := range snap.CheatSheets {
		tabIdx := i
		drawButton(screen, t, rectF{X: tx, Y: r.Y + hdrH + t.S(6), W: tabW, H: t.S(20)}, truncate(s.Title, 14), mx, my, i == idx, func() {
			h.sheetIdx = tabIdx
		}, &h.hits)
		tx += tabW + tabGap
	}

	y := r.Y + hdrH + t.S(32)
	for _, row := range sheet.Rows {
		drawText(screen, t.FontSmall, row.Key, float64(r.X+t.S(12)), float64(y), t.ToneColor(row.Tone))
		drawText(screen, t.FontMono, row.Value, float64(r.X+t.S(142)), float64(y), t.TextPrimary)
		drawText(screen, t.FontSmall, row.Note, float64(r.X+t.S(250)), float64(y), t.TextMuted)
		y += t.S(22)
	}
	return r
}

func (h *OverlayHost) drawWidgetHub(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(280)
	hdrH := t.S(32)
	items := []struct {
		id    domain.WidgetID
		label string
	}{
		{domain.WidgetSettings, "Appearance & Hotkeys"},
		{domain.WidgetEconomyBar, "Economy Bar"},
		{domain.WidgetTradeWhisper, "Trade Whispers"},
		{domain.WidgetStopwatch, "Zone Timer"},
		{domain.WidgetStashRegex, "Stash Regex"},
		{domain.WidgetChatCommands, "Chat Commands"},
		{domain.WidgetCheatSheet, "Cheat Sheets"},
	}
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(64) + float32(len(items))*t.S(26)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "POE2 Helper", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	pcKey := snap.Hotkeys.PriceCheck
	if pcKey == "" {
		pcKey = "Ctrl+E"
	}
	drawText(screen, t.FontSmall, "Price Check: "+pcKey+"  ·  PoE2 only", float64(r.X+t.S(10)), float64(r.Y+hdrH+t.S(6)), t.TextMuted)

	y := r.Y + hdrH + t.S(26)
	for _, it := range items {
		wid := it.id
		vis := h.isVisible(wid)
		drawButton(screen, t, rectF{X: r.X + t.S(10), Y: y, W: w - t.S(20), H: t.S(22)}, it.label, mx, my, vis, func() {
			if h.isVisible(wid) {
				h.HideWidget(wid)
			} else {
				h.ShowWidget(wid, true)
			}
		}, &h.hits)
		y += t.S(26)
	}
	btnW := (w - t.S(26)) / 2
	drawButton(screen, t, rectF{X: r.X + t.S(10), Y: y + t.S(4), W: btnW, H: t.S(24)}, "Refresh", mx, my, false, func() {
		if h.cb.OnRefreshEconomy != nil {
			h.cb.OnRefreshEconomy()
		}
	}, &h.hits)
	drawButton(screen, t, rectF{X: r.X + t.S(16) + btnW, Y: y + t.S(4), W: btnW, H: t.S(24)}, "Hide All", mx, my, false, func() {
		h.HideAll()
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawSettings(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	t := h.theme
	w := t.S(370)
	hdrH := t.S(32)
	r := rectF{X: l.X, Y: l.Y, W: w, H: hdrH + t.S(342)}
	drawCard(screen, t, r, t.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - t.S(30), H: hdrH}})
	drawText(screen, t.FontTitle, "Settings", float64(r.X+t.S(10)), float64(r.Y+t.S(7)), t.TextPrimary)
	drawButton(screen, t, rectF{X: r.X + w - t.S(24), Y: r.Y + t.S(6), W: t.S(18), H: hdrH - t.S(12)}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	pad := t.S(12)
	inner := w - pad*2
	y := r.Y + hdrH + t.S(10)
	rowH := t.S(22)
	gap := t.S(6)

	// Theme row.
	drawText(screen, t.FontSmall, "Theme", float64(r.X+pad), float64(y+t.S(4)), t.TextMuted)
	tw := (inner - t.S(92) - gap*2) / 3
	tx := r.X + pad + t.S(92)
	for _, name := range ThemeNames {
		n := name
		label := strings.ToUpper(n[:1]) + n[1:]
		drawButton(screen, t, rectF{X: tx, Y: y, W: tw, H: rowH}, label, mx, my, t.Style.Theme == n, func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.Theme = n
				u.AccentColor = defaultAccentFor(n)
			})
		}, &h.hits)
		tx += tw + gap
	}
	y += t.S(28)

	// Accent color swatches.
	drawText(screen, t.FontSmall, "Accent", float64(r.X+pad), float64(y+t.S(4)), t.TextMuted)
	sx := r.X + pad + t.S(92)
	sw := t.S(26)
	for _, swItem := range AccentSwatches {
		colHex := swItem.Hex
		col, _ := ParseHexColor(colHex)
		active := strings.EqualFold(t.Style.AccentColor, colHex)
		drawSwatch(screen, t, rectF{X: sx, Y: y + 1, W: sw, H: rowH - 2}, col, active, func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.AccentColor = colHex
			})
		}, &h.hits)
		sx += sw + t.S(8)
	}
	y += t.S(28)

	// Font size row.
	y = h.drawStepperRow(screen, r.X+pad, y, inner, "Font size", fmt.Sprintf("%.0f%%", t.Style.FontScale*100), mx, my,
		func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.FontScale = max(0.85, u.FontScale-0.05)
			})
		},
		func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.FontScale = min(1.40, u.FontScale+0.05)
			})
		},
	)

	// UI scale row.
	y = h.drawStepperRow(screen, r.X+pad, y, inner, "UI scale", fmt.Sprintf("%.0f%%", t.Style.UIScale*100), mx, my,
		func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.UIScale = max(0.85, u.UIScale-0.05)
			})
		},
		func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.UIScale = min(1.35, u.UIScale+0.05)
			})
		},
	)

	// Background opacity row.
	y = h.drawStepperRow(screen, r.X+pad, y, inner, "Opacity", fmt.Sprintf("%.0f%%", t.Style.Opacity*100), mx, my,
		func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.Opacity = max(0.55, u.Opacity-0.05)
			})
		},
		func() {
			h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
				u.Opacity = min(1.00, u.Opacity+0.05)
			})
		},
	)

	// Divider.
	vector.FillRect(screen, r.X+pad, y+2, inner, 1, t.BorderDim, false)
	y += t.S(10)

	// Hotkey preset row (WASD-safe default!).
	preset := snap.Hotkeys.Preset
	if preset == "" {
		preset = "wasd"
	}
	drawText(screen, t.FontSmall, "Hotkeys", float64(r.X+pad), float64(y+t.S(4)), t.TextMuted)
	hw := (inner - t.S(92) - gap) / 2
	drawButton(screen, t, rectF{X: r.X + pad + t.S(92), Y: y, W: hw, H: rowH}, "WASD (Ctrl+E)", mx, my, preset == "wasd", func() {
		h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
			u.HotkeyPreset = "wasd"
		})
	}, &h.hits)
	drawButton(screen, t, rectF{X: r.X + pad + t.S(92) + hw + gap, Y: y, W: hw, H: rowH}, "Classic (Ctrl+D)", mx, my, preset == "classic", func() {
		h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
			u.HotkeyPreset = "classic"
		})
	}, &h.hits)
	y += t.S(28)

	// Only-in-PoE2 & Auto-hide toggles.
	halfW := (inner - gap) / 2
	inGameLabel := "In-Game Only: ON"
	if !snap.Hotkeys.OnlyInGame {
		inGameLabel = "In-Game Only: OFF"
	}
	drawButton(screen, t, rectF{X: r.X + pad, Y: y, W: halfW, H: rowH}, inGameLabel, mx, my, snap.Hotkeys.OnlyInGame, func() {
		h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
			u.OnlyInGame = !u.OnlyInGame
		})
	}, &h.hits)
	blurLabel := "Hide on Alt+Tab: ON"
	if !snap.AutoHideOnBlur {
		blurLabel = "Hide on Alt+Tab: OFF"
	}
	drawButton(screen, t, rectF{X: r.X + pad + halfW + gap, Y: y, W: halfW, H: rowH}, blurLabel, mx, my, snap.AutoHideOnBlur, func() {
		h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
			u.AutoHideOnBlur = !u.AutoHideOnBlur
		})
	}, &h.hits)
	y += t.S(28)

	// Copy mode & Trade status.
	copyLabel := "Copy: " + snap.CopyMode
	drawButton(screen, t, rectF{X: r.X + pad, Y: y, W: halfW, H: rowH}, copyLabel, mx, my, snap.CopyMode == "hotkey", func() {
		next := "manual"
		if snap.CopyMode == "manual" {
			next = "hotkey"
		}
		h.emitSettingsPatch(func(u *domain.OverlaySettingsUpdate) {
			u.CopyMode = next
		})
	}, &h.hits)
	drawButton(screen, t, rectF{X: r.X + pad + halfW + gap, Y: y, W: halfW, H: rowH}, "Status: "+h.effectiveStatus(snap), mx, my, false, func() {
		h.cycleStatus()
	}, &h.hits)
	y += t.S(30)

	// Security & App section.
	sessStatus := "not configured"
	sessCol := t.TextWarn
	if snap.HasPOESESSID {
		sessStatus = "stored in DPAPI"
		sessCol = t.TextSuccess
	}
	drawText(screen, t.FontSmall, "League: "+snap.League+"  ·  POESESSID: "+sessStatus, float64(r.X+pad), float64(y), sessCol)
	y += t.S(20)
	drawButton(screen, t, rectF{X: r.X + pad, Y: y, W: inner - t.S(86), H: t.S(24)}, "Save POESESSID from Clipboard", mx, my, false, func() {
		if h.cb.OnSavePOESESSID != nil {
			_ = h.cb.OnSavePOESESSID("")
		}
	}, &h.hits)
	drawButton(screen, t, rectF{X: r.X + pad + inner - t.S(80), Y: y, W: t.S(80), H: t.S(24)}, "Quit", mx, my, false, func() {
		if h.cb.OnQuit != nil {
			h.cb.OnQuit()
		}
	}, &h.hits)
	y += t.S(30)

	if snap.GameWindow.ExclusiveFullscreen {
		drawText(screen, t.FontSmall, "! Switch PoE2 to Windowed Fullscreen", float64(r.X+pad), float64(y), t.TextDanger)
	} else if snap.GameWindow.Found {
		drawText(screen, t.FontSmall, fmt.Sprintf("PoE2: %dx%d · DPI %.0f%% · FG=%v", snap.GameWindow.ClientRect.W, snap.GameWindow.ClientRect.H, snap.GameWindow.DPIScale*100, snap.GameWindow.Foreground), float64(r.X+pad), float64(y), t.TextSuccess)
	} else {
		drawText(screen, t.FontSmall, "PoE2 window not detected", float64(r.X+pad), float64(y), t.TextMuted)
	}
	return r
}

func (h *OverlayHost) drawStepperRow(screen *ebiten.Image, x, y, width float32, label, value string, mx, my float32, onDec, onInc func()) float32 {
	t := h.theme
	rowH := t.S(22)
	drawText(screen, t.FontSmall, label, float64(x), float64(y+t.S(4)), t.TextMuted)
	ctrlX := x + t.S(92)
	ctrlW := width - t.S(92)
	btnW := t.S(34)
	drawButton(screen, t, rectF{X: ctrlX, Y: y, W: btnW, H: rowH}, "-", mx, my, false, onDec, &h.hits)
	drawText(screen, t.FontMono, value, float64(ctrlX+ctrlW/2-t.S(16)), float64(y+t.S(4)), t.TextPrimary)
	drawButton(screen, t, rectF{X: ctrlX + ctrlW - btnW, Y: y, W: btnW, H: rowH}, "+", mx, my, false, onInc, &h.hits)
	return y + t.S(28)
}

func shortAge(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

func formatDuration(d time.Duration) string {
	total := int(d.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
