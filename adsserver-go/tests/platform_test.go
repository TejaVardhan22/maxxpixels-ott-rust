package tests

import (
	"strings"
	"testing"
	"time"

	"adsserver-go/internal/budget"
	"adsserver-go/internal/decision"
	"adsserver-go/internal/frequency"
	"adsserver-go/internal/repository"
	"adsserver-go/internal/targeting"
	"adsserver-go/pkg/crypto"
	"adsserver-go/pkg/money"
)

// TestTargetingRules validates Geo, Device, and Segment targeting checks.
func TestTargetingRules(t *testing.T) {
	req := &targeting.AdRequest{
		Device: targeting.DeviceContext{Type: "mobile", OS: "android"},
		Context: targeting.ContextGeo{Country: "IN"},
		User: targeting.UserContext{Segments: []string{"tech-audiences"}},
	}

	rules := []repository.TargetingRule{
		{
			RuleType: "GEO_COUNTRY",
			Operator: "INCLUDE",
			Values:   []string{"IN", "US"},
		},
		{
			RuleType: "DEVICE_TYPE",
			Operator: "INCLUDE",
			Values:   []string{"mobile"},
		},
		{
			RuleType: "AUDIENCE",
			Operator: "INCLUDE",
			Values:   []string{"tech-audiences"},
		},
	}

	if !targeting.Evaluate(rules, req) {
		t.Error("Targeting check failed to evaluate matching parameters")
	}

	// Test exclusion rule
	rules = append(rules, repository.TargetingRule{
		RuleType: "DEVICE_OS",
		Operator: "EXCLUDE",
		Values:   []string{"ios"},
	})

	if !targeting.Evaluate(rules, req) {
		t.Error("Exclusion rule failed to evaluate matching conditions")
	}
}

// TestCryptoToken checks encryption and decryption integrity of short-lived tracking tokens.
func TestCryptoToken(t *testing.T) {
	secret := "production-secret-token-key-32bytes"
	key := crypto.DeriveKey(secret)

	orig := &crypto.TrackingToken{
		TenantID:       "tenant-1",
		CampaignID:     "cam-1",
		AdGroupID:      "group-1",
		CreativeID:     "cre-1",
		DestinationURL: "https://example.com/target",
		Cost:           "0.0500",
		ExpiresAt:      time.Now().Add(1 * time.Hour).Unix(),
	}

	tokenStr, err := crypto.EncryptAndSignToken(orig, key)
	if err != nil {
		t.Fatalf("Failed to encrypt token: %v", err)
	}

	decrypted, err := crypto.DecryptAndVerifyToken(tokenStr, key)
	if err != nil {
		t.Fatalf("Failed to decrypt token: %v", err)
	}

	if decrypted.CampaignID != orig.CampaignID || decrypted.DestinationURL != orig.DestinationURL {
		t.Errorf("Mismatch in decrypted payload. Got CampaignID: %s, DestinationURL: %s", decrypted.CampaignID, decrypted.DestinationURL)
	}
}

// TestVASTGeneration ensures generated VAST XML maps nodes properly.
func TestVASTGeneration(t *testing.T) {
	c := repository.Campaign{
		ID:   "c-1",
		Name: "Test Video Campaign",
	}

	duration := 15
	cr := repository.Creative{
		ID:             "cr-1",
		AssetURL:       "https://cdn.example.com/ad.mp4",
		DestinationURL: "https://example.com/click",
		Duration:       &duration,
		MimeType:       nil,
	}

	xml := decision.GenerateVASTXML(c, cr, "https://ads.example.com/t/i/token", "https://ads.example.com/t/c/token")

	if !strings.Contains(xml, "<VAST version=\"4.2\"") {
		t.Error("Generated XML is missing VAST v4.2 declaration wrapper")
	}
	if !strings.Contains(xml, "<MediaFile") {
		t.Error("Generated XML is missing linear MediaFile declarations")
	}
	if !strings.Contains(xml, "<ClickThrough>") {
		t.Error("Generated XML is missing ClickThrough redirect target nodes")
	}
}

// TestFrequencyParsing checks frequency configuration mapping.
func TestFrequencyParsing(t *testing.T) {
	cfgJSON := `{"caps": [{"limit": 3, "window_seconds": 86400, "scope": "campaign"}]}`
	cfg, err := frequency.ParseConfig(cfgJSON)
	if err != nil {
		t.Fatalf("Failed to parse cap configuration: %v", err)
	}

	if len(cfg.Caps) != 1 || cfg.Caps[0].Limit != 3 || cfg.Caps[0].Scope != "campaign" {
		t.Errorf("Cap parse config mismatch: %+v", cfg)
	}
}

// TestMicroUnitsMath checks decimal to integer conversions for Redis calculations.
func TestMicroUnitsMath(t *testing.T) {
	micro := budget.ToMicroUnits(15.755)
	if micro != 157550 {
		t.Errorf("ToMicroUnits conversion error, expected 157550, got %d", micro)
	}

	val := budget.FromMicroUnits(157550)
	if val != 15.755 {
		t.Errorf("FromMicroUnits conversion error, expected 15.755, got %f", val)
	}
}

// TestMoneyDecimal checks transactional decimal parsing and string display.
func TestMoneyDecimal(t *testing.T) {
	m1, _ := money.FromString("100.5000")
	m2, _ := money.FromString("20.2500")

	res := m1.Add(m2)
	if res.String() != "120.7500" {
		t.Errorf("Fixed-point addition error, expected 120.7500, got %s", res.String())
	}

	if res.Display() != "120.75" {
		t.Errorf("Display format error, expected 120.75, got %s", res.Display())
	}
}
