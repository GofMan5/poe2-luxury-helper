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
	r := rectF{X: l.X, Y: l.Y, W: 390, H: 32}
	vector.FillRect(screen, r.X, r.Y, r.W, r.H, h.theme.BgCard, false)
	vector.FillRect(screen, r.X, r.Y, r.W, 2, h.theme.AccentGold, false)
	vector.StrokeRect(screen, r.X, r.Y, r.W, r.H, 1, h.theme.BorderDim, false)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 72, H: r.H}})

	rates := valuation.DefaultRates()
	if snap.Economy != nil {
		rates = valuation.NormalizeRates(snap.Economy.Rates)
	}
	label := fmt.Sprintf("1 div = %.0f ex  |  1 ex = %.1f c  |  %s",
		rates.ExaltPerDivine, rates.ChaosPerExalt, truncate(snap.League, 14))
	drawText(screen, h.theme.FontMono, label, float64(r.X+10), float64(r.Y+9), h.theme.TextPrimary)

	// Rate-limit health indicator dot.
	dotColor := h.theme.TextSuccess
	for _, rl := range snap.RateLimits {
		if rl.Throttled {
			dotColor = h.theme.TextDanger
			break
		}
	}
	vector.DrawFilledCircle(screen, r.X+r.W-60, r.Y+16, 4, dotColor, true)
	drawButton(screen, h.theme, rectF{X: r.X + r.W - 46, Y: r.Y + 5, W: 40, H: 22}, "Hub", mx, my, false, func() {
		h.ToggleHub()
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawPriceCheck(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	res := snap.PriceResult
	item := res.Item
	const w float32 = 440
	modsShown := min(len(item.Mods), 8)
	listingsShown := min(len(res.Listings), 6)
	height := float32(155 + modsShown*24 + 38)
	if len(res.Listings) > 0 {
		height += float32(28 + listingsShown*22)
	} else if res.LoadingLive || res.ErrorText != "" {
		height += 28
	}
	r := rectF{X: l.X, Y: l.Y, W: w, H: height}
	accent := h.theme.RarityColor(item.Rarity)
	drawCard(screen, h.theme, r, accent)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 76, H: 30}})

	drawText(screen, h.theme.FontTitle, truncate(item.DisplayName(), 36), float64(r.X+10), float64(r.Y+6), accent)
	pinLabel := "Pin"
	if l.Pinned {
		pinLabel = "Pinned"
	}
	drawButton(screen, h.theme, rectF{X: r.X + w - 72, Y: r.Y + 5, W: 44, H: 20}, pinLabel, mx, my, l.Pinned, func() {
		h.togglePin(l.ID)
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	y := r.Y + 38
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
	drawText(screen, h.theme.FontSmall, strings.Join(metaParts, "  •  "), float64(r.X+10), float64(y), h.theme.TextMuted)
	y += 18

	// Weapon DPS / Armour / Waystone summary strip.
	if item.Weapon != nil && item.Weapon.TotalDPS > 0 {
		dpsLine := fmt.Sprintf("DPS %.0f (p%.0f / e%.0f)  •  APS %.2f  •  Crit %.1f%%",
			item.Weapon.TotalDPS, item.Weapon.PhysDPS, item.Weapon.ElemDPS, item.Weapon.AttacksPer, item.Weapon.CritChance)
		drawText(screen, h.theme.FontMono, dpsLine, float64(r.X+10), float64(y), h.theme.AccentCyan)
		y += 18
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
		drawText(screen, h.theme.FontMono, strings.Join(parts, "  •  "), float64(r.X+10), float64(y), h.theme.AccentCyan)
		y += 18
	} else if item.Waystone != nil && item.Waystone.Tier > 0 {
		ws := fmt.Sprintf("T%d Waystone  •  Drop +%d%%  •  Rarity +%d%%  •  Pack +%d%%",
			item.Waystone.Tier, item.Waystone.DropChancePct, item.Waystone.ItemRarityPct, item.Waystone.PackSizePct)
		drawText(screen, h.theme.FontMono, ws, float64(r.X+10), float64(y), h.theme.AccentGold)
		y += 18
	}

	// Valuation banner + Sparkline.
	vector.FillRect(screen, r.X+8, y, w-16, 46, h.theme.BgRowAlt, false)
	vector.StrokeRect(screen, r.X+8, y, w-16, 46, 1, h.theme.BorderDim, false)
	if res.Stats != nil {
		headline := valuation.FormatPrice(res.Stats.Median, res.Stats.Currency)
		drawText(screen, h.theme.FontTitle, headline, float64(r.X+16), float64(y+6), h.theme.AccentGold)
		rng := fmt.Sprintf("p25 %s  •  p75 %s  •  n=%d (%s)",
			valuation.FormatPrice(res.Stats.P25, res.Stats.Currency),
			valuation.FormatPrice(res.Stats.P75, res.Stats.Currency),
			res.Stats.Count, res.Stats.Confidence)
		drawText(screen, h.theme.FontSmall, rng, float64(r.X+16), float64(y+27), h.theme.TextMuted)
		if res.Stats.PriceFixAlert {
			drawText(screen, h.theme.FontSmall, "PRICE-FIX?", float64(r.X+w-92), float64(y+6), h.theme.TextDanger)
		}
	} else if res.LocalMatch != nil {
		lm := res.LocalMatch
		unit := "ex"
		val := lm.ExaltValue
		if lm.DivineValue >= 0.85 {
			unit = "div"
			val = lm.DivineValue
		}
		drawText(screen, h.theme.FontTitle, valuation.FormatPrice(val, unit), float64(r.X+16), float64(y+6), h.theme.AccentGold)
		deltaCol := h.theme.TextSuccess
		if lm.Change24h < 0 {
			deltaCol = h.theme.TextDanger
		}
		drawText(screen, h.theme.FontSmall, fmt.Sprintf("%s cache  •  %.1f%% 24h", lm.Source, lm.Change24h), float64(r.X+16), float64(y+27), deltaCol)
		drawSparkline(screen, lm.Sparkline, rectF{X: r.X + w - 122, Y: y + 8, W: 102, H: 30}, deltaCol)
	} else {
		drawText(screen, h.theme.FontBody, "Select mods & click Live Search", float64(r.X+16), float64(y+14), h.theme.TextMuted)
	}
	y += 54

	// Interactive modifier checkboxes + tier badges + roll bars.
	for i := range modsShown {
		m := item.Mods[i]
		rowR := rectF{X: r.X + 8, Y: y, W: w - 16, H: 22}
		if i%2 == 1 {
			vector.FillRect(screen, rowR.X, rowR.Y, rowR.W, rowR.H, h.theme.BgRow, false)
		}
		chkLabel := "[ ]"
		if h.isModSelected(i, m.Selected) {
			chkLabel = "[x]"
		}
		idx := i
		drawButton(screen, h.theme, rectF{X: rowR.X + 2, Y: rowR.Y + 2, W: 24, H: 18}, chkLabel, mx, my, h.isModSelected(i, m.Selected), func() {
			h.toggleMod(idx, m.Selected)
		}, &h.hits)

		tag := ""
		if m.Tier > 0 {
			prefix := "T"
			if m.Affix == domain.AffixPrefix {
				prefix = "P"
			} else if m.Affix == domain.AffixSuffix {
				prefix = "S"
			}
			tag = fmt.Sprintf("%s%d ", prefix, m.Tier)
		}
		txtCol := h.theme.TextPrimary
		if m.Tier == 1 {
			txtCol = h.theme.AccentGold
		}
		drawText(screen, h.theme.FontSmall, truncate(tag+m.RawText, 50), float64(rowR.X+30), float64(rowR.Y+5), txtCol)
		if m.HasRange {
			barCol := h.theme.AccentCyan
			if m.RollPercent >= 90 {
				barCol = h.theme.AccentGold
			}
			drawProgressBar(screen, rectF{X: rowR.X + rowR.W - 46, Y: rowR.Y + 8, W: 42, H: 6}, m.RollPercent, h.theme.BgHeader, barCol)
		}
		y += 24
	}

	// Status & Action button strip.
	y += 4
	status := h.statusOpt
	if status == "" {
		status = snap.StatusOption
	}
	drawButton(screen, h.theme, rectF{X: r.X + 8, Y: y, W: 76, H: 24}, status, mx, my, true, func() {
		h.cycleStatus()
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + 90, Y: y, W: 96, H: 24}, "Live Search", mx, my, false, func() {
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
	drawButton(screen, h.theme, rectF{X: r.X + 192, Y: y, W: 74, H: 24}, "Trade Web", mx, my, false, func() {
		if res.SearchURL != "" && h.cb.OnOpenURL != nil {
			h.cb.OnOpenURL(res.SearchURL)
		}
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + 272, Y: y, W: 64, H: 24}, "PoE2DB", mx, my, false, func() {
		if res.WikiURL != "" && h.cb.OnOpenURL != nil {
			h.cb.OnOpenURL(res.WikiURL)
		}
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + 342, Y: y, W: 88, H: 24}, "Copy Name", mx, my, false, func() {
		if h.cb.OnCopyText != nil {
			h.cb.OnCopyText(item.LookupKey())
		}
	}, &h.hits)
	y += 30

	// Live listing rows.
	if res.LoadingLive {
		drawText(screen, h.theme.FontSmall, "Querying api/trade2 (rate-limit safe)...", float64(r.X+12), float64(y+4), h.theme.AccentCyan)
	} else if res.ErrorText != "" {
		drawText(screen, h.theme.FontSmall, truncate(res.ErrorText, 58), float64(r.X+12), float64(y+4), h.theme.TextDanger)
	} else if listingsShown > 0 {
		drawText(screen, h.theme.FontSmall, fmt.Sprintf("Top %d of %d listings:", listingsShown, res.TotalFound), float64(r.X+12), float64(y+2), h.theme.TextMuted)
		y += 18
		for i := range listingsShown {
			lst := res.Listings[i]
			rowR := rectF{X: r.X + 8, Y: y, W: w - 16, H: 20}
			if i%2 == 0 {
				vector.FillRect(screen, rowR.X, rowR.Y, rowR.W, rowR.H, h.theme.BgRow, false)
			}
			stCol := h.theme.TextSuccess
			if lst.Status == "securable" {
				stCol = h.theme.AccentGold
			} else if lst.Status != "online" {
				stCol = h.theme.TextMuted
			}
			drawText(screen, h.theme.FontMono, valuation.FormatPrice(lst.Price.Value, lst.Price.Currency), float64(rowR.X+6), float64(rowR.Y+4), h.theme.AccentGold)
			drawText(screen, h.theme.FontSmall, lst.Status, float64(rowR.X+98), float64(rowR.Y+4), stCol)
			drawText(screen, h.theme.FontSmall, truncate(lst.AccountName, 18), float64(rowR.X+166), float64(rowR.Y+4), h.theme.TextPrimary)
			drawText(screen, h.theme.FontSmall, shortAge(lst.IndexedAt), float64(rowR.X+w-102), float64(rowR.Y+4), h.theme.TextMuted)
			if lst.WhisperText != "" {
				wh := lst.WhisperText
				drawButton(screen, h.theme, rectF{X: rowR.X + w - 62, Y: rowR.Y + 2, W: 44, H: 16}, "Copy", mx, my, false, func() {
					if h.cb.OnCopyText != nil {
						h.cb.OnCopyText(wh)
					}
				}, &h.hits)
			}
			y += 22
		}
	}
	return r
}

func (h *OverlayHost) drawMapCheck(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	rep := snap.MapReport
	const w float32 = 340
	modsN := min(len(rep.Mods), 8)
	r := rectF{X: l.X, Y: l.Y, W: w, H: float32(94 + modsN*20)}
	accent := h.theme.ToneColor(string(rep.Overall))
	drawCard(screen, h.theme, r, accent)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})

	drawText(screen, h.theme.FontTitle, fmt.Sprintf("Waystone T%d Check (%s)", rep.Tier, strings.ToUpper(string(rep.Overall))), float64(r.X+10), float64(r.Y+6), accent)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	stats := fmt.Sprintf("Drop +%d%% • Rarity +%d%% • Pack +%d%% • D:%d W:%d",
		rep.DropChance, rep.Rarity, rep.PackSize, rep.DangerCount, rep.WarnCount)
	drawText(screen, h.theme.FontSmall, stats, float64(r.X+10), float64(r.Y+36), h.theme.TextMuted)
	y := r.Y + 56
	for i := range modsN {
		m := rep.Mods[i]
		drawText(screen, h.theme.FontSmall, truncate(m.Text, 44), float64(r.X+10), float64(y), h.theme.ToneColor(string(m.Severity)))
		y += 20
	}
	regex := rep.StashRegex
	drawButton(screen, h.theme, rectF{X: r.X + 10, Y: r.Y + r.H - 28, W: w - 20, H: 22}, "Copy Anti-Hazard Stash Regex", mx, my, false, func() {
		if h.cb.OnCopyText != nil {
			h.cb.OnCopyText(regex)
		}
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawTradeWhispers(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 340
	n := min(len(snap.Whispers), 5)
	if n == 0 {
		n = 1
	}
	r := rectF{X: l.X, Y: l.Y, W: w, H: float32(38 + n*44)}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "Trade Whispers", float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	y := r.Y + 36
	if len(snap.Whispers) == 0 {
		drawText(screen, h.theme.FontSmall, "Listening to Client.txt for trade whispers...", float64(r.X+10), float64(y+10), h.theme.TextMuted)
		return r
	}
	for i := range min(len(snap.Whispers), 5) {
		wh := snap.Whispers[i]
		vector.FillRect(screen, r.X+8, y, w-16, 40, h.theme.BgRow, false)
		drawText(screen, h.theme.FontSmall, truncate(wh.PlayerName+" • "+wh.PriceText, 30), float64(r.X+14), float64(y+4), h.theme.AccentGold)
		drawText(screen, h.theme.FontSmall, truncate(wh.ItemName, 26), float64(r.X+14), float64(y+21), h.theme.TextPrimary)
		player := wh.PlayerName
		drawButton(screen, h.theme, rectF{X: r.X + w - 108, Y: y + 10, W: 46, H: 20}, "Inv", mx, my, false, func() {
			if h.cb.OnExecuteChatCommand != nil {
				h.cb.OnExecuteChatCommand(domain.ChatCommand{Label: "Invite", Command: "/invite " + player})
			}
		}, &h.hits)
		drawButton(screen, h.theme, rectF{X: r.X + w - 58, Y: y + 10, W: 46, H: 20}, "TY", mx, my, false, func() {
			if h.cb.OnExecuteChatCommand != nil {
				h.cb.OnExecuteChatCommand(domain.ChatCommand{Label: "TY", Command: "@" + player + " ty, gl!"})
			}
		}, &h.hits)
		y += 44
	}
	return r
}

func (h *OverlayHost) drawLiveFeed(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 340
	n := max(1, min(len(snap.LiveMatches), 5))
	r := rectF{X: l.X, Y: l.Y, W: w, H: float32(38 + n*28)}
	drawCard(screen, h.theme, r, h.theme.AccentCyan)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "Live Search Feed", float64(r.X+10), float64(r.Y+6), h.theme.AccentCyan)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)
	y := r.Y + 36
	if len(snap.LiveMatches) == 0 {
		drawText(screen, h.theme.FontSmall, "No active WebSocket matches yet.", float64(r.X+10), float64(y+4), h.theme.TextMuted)
		return r
	}
	for i := range min(len(snap.LiveMatches), 5) {
		m := snap.LiveMatches[i]
		txt := fmt.Sprintf("%s • %s", valuation.FormatPrice(m.Listing.Price.Value, m.Listing.Price.Currency), truncate(m.Listing.ItemName, 22))
		drawText(screen, h.theme.FontSmall, txt, float64(r.X+10), float64(y+6), h.theme.TextPrimary)
		if m.Listing.WhisperText != "" {
			wt := m.Listing.WhisperText
			drawButton(screen, h.theme, rectF{X: r.X + w - 58, Y: y + 2, W: 48, H: 18}, "Copy", mx, my, false, func() {
				if h.cb.OnCopyText != nil {
					h.cb.OnCopyText(wt)
				}
			}, &h.hits)
		}
		y += 28
	}
	return r
}

func (h *OverlayHost) drawStopwatch(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	r := rectF{X: l.X, Y: l.Y, W: 260, H: 84}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "Zone & Stopwatch", float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + r.W - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	zone := snap.CurrentZone
	if zone == "" {
		zone = "Waiting for zone..."
	}
	elapsed := h.watchElapsed
	if h.watchRunning {
		elapsed += time.Since(h.watchStarted)
	}
	drawText(screen, h.theme.FontSmall, truncate(zone, 28), float64(r.X+10), float64(r.Y+36), h.theme.TextPrimary)
	drawText(screen, h.theme.FontMono, formatDuration(elapsed), float64(r.X+10), float64(r.Y+55), h.theme.AccentCyan)
	label := "Start"
	if h.watchRunning {
		label = "Pause"
	}
	drawButton(screen, h.theme, rectF{X: r.X + 124, Y: r.Y + 52, W: 58, H: 22}, label, mx, my, h.watchRunning, func() {
		if h.watchRunning {
			h.watchElapsed += time.Since(h.watchStarted)
			h.watchRunning = false
		} else {
			h.watchStarted = time.Now()
			h.watchRunning = true
		}
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + 188, Y: r.Y + 52, W: 58, H: 22}, "Reset", mx, my, false, func() {
		h.watchRunning = false
		h.watchElapsed = 0
	}, &h.hits)
	return r
}

func (h *OverlayHost) drawStashRegex(screen *ebiten.Image, l domain.WidgetLayout, _ domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 320
	r := rectF{X: l.X, Y: l.Y, W: w, H: 112}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "Stash Regex Builder", float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	presets := []struct {
		label string
		regex string
	}{
		{"Safe Waystones", mapcheck.BuildStashRegex(mapcheck.DefaultDangerMods[:6], nil, 0, 0)},
		{"High Rarity+Quant", mapcheck.BuildStashRegex(nil, []string{"rarity", "pack size"}, 0, 60)},
		{"Unique/Currency", `"currency|unique"`},
	}
	y := r.Y + 38
	for _, p := range presets {
		rx := p.regex
		drawButton(screen, h.theme, rectF{X: r.X + 10, Y: y, W: w - 20, H: 20}, "Copy: "+p.label, mx, my, false, func() {
			if h.cb.OnCopyText != nil {
				h.cb.OnCopyText(rx)
			}
		}, &h.hits)
		y += 23
	}
	return r
}

func (h *OverlayHost) drawChatCommands(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 240
	cmds := snap.ChatCommands
	r := rectF{X: l.X, Y: l.Y, W: w, H: float32(42 + len(cmds)*26)}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "Chat Commands (1:1)", float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)
	y := r.Y + 36
	for _, cmd := range cmds {
		c := cmd
		lbl := c.Label
		if c.Hotkey != "" {
			lbl += " [" + c.Hotkey + "]"
		}
		drawButton(screen, h.theme, rectF{X: r.X + 10, Y: y, W: w - 20, H: 22}, lbl, mx, my, false, func() {
			if h.cb.OnExecuteChatCommand != nil {
				h.cb.OnExecuteChatCommand(c)
			}
		}, &h.hits)
		y += 26
	}
	return r
}

func (h *OverlayHost) drawCheatSheet(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 380
	if len(snap.CheatSheets) == 0 {
		return rectF{}
	}
	idx := h.sheetIdx % len(snap.CheatSheets)
	sheet := snap.CheatSheets[idx]
	r := rectF{X: l.X, Y: l.Y, W: w, H: float32(66 + len(sheet.Rows)*22)}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, sheet.Title, float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	// Sheet selector tabs (responsive width so >3 sheets never overflow).
	tx := r.X + 10
	tabGap := float32(6)
	tabW := (w - 20 - tabGap*float32(len(snap.CheatSheets)-1)) / float32(len(snap.CheatSheets))
	for i, s := range snap.CheatSheets {
		tabIdx := i
		drawButton(screen, h.theme, rectF{X: tx, Y: r.Y + 34, W: tabW, H: 20}, truncate(s.Title, 14), mx, my, i == idx, func() {
			h.sheetIdx = tabIdx
		}, &h.hits)
		tx += tabW + tabGap
	}

	y := r.Y + 60
	for _, row := range sheet.Rows {
		drawText(screen, h.theme.FontSmall, row.Key, float64(r.X+12), float64(y), h.theme.ToneColor(row.Tone))
		drawText(screen, h.theme.FontMono, row.Value, float64(r.X+142), float64(y), h.theme.TextPrimary)
		drawText(screen, h.theme.FontSmall, row.Note, float64(r.X+250), float64(y), h.theme.TextMuted)
		y += 22
	}
	return r
}

func (h *OverlayHost) drawWidgetHub(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 300
	items := []struct {
		id    domain.WidgetID
		label string
	}{
		{domain.WidgetEconomyBar, "Economy Bar"},
		{domain.WidgetTradeWhisper, "Trade Whispers"},
		{domain.WidgetLiveFeed, "Live Search Feed"},
		{domain.WidgetStopwatch, "Zone & Stopwatch"},
		{domain.WidgetStashRegex, "Stash Regex Builder"},
		{domain.WidgetChatCommands, "Chat Commands"},
		{domain.WidgetCheatSheet, "Cheat Sheets"},
		{domain.WidgetSettings, "Settings"},
	}
	r := rectF{X: l.X, Y: l.Y, W: w, H: float32(82 + len(items)*26)}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "POE2 Luxury — Widget Hub", float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	y := r.Y + 38
	for _, it := range items {
		wid := it.id
		vis := h.isVisible(wid)
		drawButton(screen, h.theme, rectF{X: r.X + 10, Y: y, W: w - 20, H: 22}, it.label, mx, my, vis, func() {
			if h.isVisible(wid) {
				h.HideWidget(wid)
			} else {
				h.ShowWidget(wid, true)
			}
		}, &h.hits)
		y += 26
	}
	drawButton(screen, h.theme, rectF{X: r.X + 10, Y: y + 4, W: 136, H: 24}, "Refresh Prices", mx, my, false, func() {
		if h.cb.OnRefreshEconomy != nil {
			h.cb.OnRefreshEconomy()
		}
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + 154, Y: y + 4, W: 136, H: 24}, "Hide All", mx, my, false, func() {
		h.HideAll()
	}, &h.hits)
	_ = snap
	return r
}

func (h *OverlayHost) drawSettings(screen *ebiten.Image, l domain.WidgetLayout, snap domain.OverlaySnapshot, mx, my float32) rectF {
	const w float32 = 340
	r := rectF{X: l.X, Y: l.Y, W: w, H: 210}
	drawCard(screen, h.theme, r, h.theme.AccentGold)
	h.drags = append(h.drags, dragRegion{ID: l.ID, Rect: rectF{X: r.X, Y: r.Y, W: r.W - 30, H: 30}})
	drawText(screen, h.theme.FontTitle, "Settings & Security", float64(r.X+10), float64(r.Y+6), h.theme.AccentGold)
	drawButton(screen, h.theme, rectF{X: r.X + w - 24, Y: r.Y + 5, W: 18, H: 20}, "x", mx, my, false, func() {
		h.HideWidget(l.ID)
	}, &h.hits)

	y := r.Y + 38
	drawText(screen, h.theme.FontSmall, "League: "+snap.League, float64(r.X+12), float64(y), h.theme.TextPrimary)
	y += 22
	drawText(screen, h.theme.FontSmall, "Copy mode: "+snap.CopyMode+"   |   Chat copy-only: "+fmt.Sprint(snap.ChatCopyOnly), float64(r.X+12), float64(y), h.theme.TextMuted)
	y += 22
	sessStatus := "not configured"
	sessCol := h.theme.TextWarn
	if snap.HasPOESESSID {
		sessStatus = "stored in Windows DPAPI"
		sessCol = h.theme.TextSuccess
	}
	drawText(screen, h.theme.FontSmall, "POESESSID: "+sessStatus, float64(r.X+12), float64(y), sessCol)
	y += 26
	drawButton(screen, h.theme, rectF{X: r.X + 12, Y: y, W: w - 24, H: 24}, "Save POESESSID from Clipboard (DPAPI)", mx, my, false, func() {
		if h.cb.OnSavePOESESSID != nil {
			_ = h.cb.OnSavePOESESSID("") // empty signals app to read safely from clipboard
		}
	}, &h.hits)
	y += 30
	drawButton(screen, h.theme, rectF{X: r.X + 12, Y: y, W: 154, H: 24}, "Status: "+h.effectiveStatus(snap), mx, my, false, func() {
		h.cycleStatus()
	}, &h.hits)
	drawButton(screen, h.theme, rectF{X: r.X + 174, Y: y, W: 154, H: 24}, "Quit App", mx, my, false, func() {
		if h.cb.OnQuit != nil {
			h.cb.OnQuit()
		}
	}, &h.hits)
	y += 32
	if snap.GameWindow.ExclusiveFullscreen {
		drawText(screen, h.theme.FontSmall, "! PoE2 is Exclusive Fullscreen — switch to Borderless!", float64(r.X+12), float64(y), h.theme.TextDanger)
	} else if snap.GameWindow.Found {
		drawText(screen, h.theme.FontSmall, fmt.Sprintf("PoE2 detected (%dx%d, DPI %.0f%%)", snap.GameWindow.ClientRect.W, snap.GameWindow.ClientRect.H, snap.GameWindow.DPIScale*100), float64(r.X+12), float64(y), h.theme.TextSuccess)
	} else {
		drawText(screen, h.theme.FontSmall, "PoE2 window not detected yet", float64(r.X+12), float64(y), h.theme.TextMuted)
	}
	return r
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
