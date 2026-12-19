package domain

import "testing"

func TestDomainHelpers(t *testing.T) {
	dr := DamageRange{Min: 10, Max: 30}
	if dr.Average() != 20 {
		t.Fatalf("expected avg 20, got %v", dr.Average())
	}

	u := Item{Rarity: RarityUnique, Name: "Headhunter", BaseType: "Heavy Belt"}
	if u.DisplayName() != "Headhunter — Heavy Belt" {
		t.Fatalf("unexpected DisplayName: %q", u.DisplayName())
	}
	if u.LookupKey() != "Headhunter" {
		t.Fatalf("unexpected LookupKey: %q", u.LookupKey())
	}
	r := Item{Rarity: RarityRare, Name: "Doom Coil", BaseType: "Gold Ring", Mods: []ItemMod{
		{Affix: AffixPrefix, Values: []float64{75}},
		{Affix: AffixSuffix, Values: []float64{30, 40}},
	}}
	if r.LookupKey() != "Gold Ring" {
		t.Fatalf("unexpected rare LookupKey: %q", r.LookupKey())
	}
	p, s := r.ModCountByKind()
	if p != 1 || s != 1 {
		t.Fatalf("expected 1p/1s, got %dp/%ds", p, s)
	}
	if r.Mods[0].PrimaryValue() != 75 || (ItemMod{}).PrimaryValue() != 0 {
		t.Fatal("PrimaryValue mismatch")
	}

	snap := EconomySnapshot{Items: map[string]EconomyItem{"divine orb": {Name: "Divine Orb", ChaosValue: 20}}}
	if _, ok := snap.Lookup("  DIVINE ORB "); !ok {
		t.Fatal("expected normalized lookup hit")
	}
	if _, ok := (*EconomySnapshot)(nil).Lookup("divine orb"); ok {
		t.Fatal("nil snapshot lookup should return false")
	}
}
