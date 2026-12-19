// Package cheatsheets provides built-in quick-reference PoE2 cards for the overlay.
package cheatsheets

import "github.com/gofman5/poe2-luxury-helper/internal/domain"

// DefaultSheets returns built-in luxury PoE2 cheat sheets (EE2 Cheat Sheet widget parity).
func DefaultSheets() []domain.CheatSheet {
	return []domain.CheatSheet{
		{
			ID:    "resistances",
			Title: "Resistances & Ailments",
			Rows: []domain.CheatSheetRow{
				{Key: "Cap", Value: "75% (max 90%)", Note: "Elemental & Chaos cap", Tone: "gold"},
				{Key: "Fire / Ignite", Value: "DoT over time", Note: "Scales off hit size", Tone: "fire"},
				{Key: "Cold / Chill & Freeze", Value: "Slow / Stop", Note: "Threshold based", Tone: "cold"},
				{Key: "Lightning / Shock", Value: "Increased dmg taken", Note: "Huge boss multiplier", Tone: "lightning"},
				{Key: "Chaos / Poison", Value: "Ignores ES (or 2x)", Note: "Keep Chaos res positive", Tone: "chaos"},
			},
		},
		{
			ID:    "waystone_tiers",
			Title: "Waystone & Endgame Quick Ref",
			Rows: []domain.CheatSheetRow{
				{Key: "T1 - T5", Value: "Lvl 65 - 69", Note: "Early Atlas sustain", Tone: "muted"},
				{Key: "T6 - T10", Value: "Lvl 70 - 74", Note: "Check Ele Weak / Crit", Tone: "gold"},
				{Key: "T11 - T15", Value: "Lvl 75 - 79", Note: "High danger mods", Tone: "danger"},
				{Key: "T16", Value: "Lvl 80+", Note: "Corrupted / Irradiated", Tone: "chaos"},
				{Key: "Revives", Value: "Limit per map", Note: "Check before Delirium", Tone: "gold"},
			},
		},
		{
			ID:    "hotkeys",
			Title: "Hotkeys (PoE2 Only)",
			Rows: []domain.CheatSheetRow{
				{Key: "Ctrl + E", Value: "Price Check", Note: "WASD-safe default", Tone: "gold"},
				{Key: "Ctrl + Alt + E", Value: "Pinned Check", Note: "Stays open for compare", Tone: "gold"},
				{Key: "Alt + Q", Value: "PoE2DB Wiki", Note: "Lookup hovered item", Tone: "cold"},
				{Key: "Shift + Space", Value: "Menu / Hub", Note: "Themes, fonts, widgets", Tone: "gold"},
				{Key: "F5 / F9", Value: "/hideout / /exit", Note: "Strictly 1 action each", Tone: "muted"},
				{Key: "Ctrl + Alt + H", Value: "Panic Hide", Note: "Hide overlay immediately", Tone: "danger"},
			},
		},
	}
}
