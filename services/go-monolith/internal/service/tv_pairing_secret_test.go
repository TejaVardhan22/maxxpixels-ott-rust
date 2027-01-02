package service

import (
	"context"
	"testing"
)

func TestTVPairingPollingSecret(t *testing.T) {
	ctx := context.Background()
	s := &AuthDomainService{tvCodes: make(map[string]*tvPairSession)}
	secret := "test-only-polling-secret"
	created := s.GenerateTVCode(ctx, map[string]interface{}{"pollSecret": secret})
	code, _ := created["code"].(string)
	if created["securePolling"] != true || len(code) != 6 {
		t.Fatal("secure code generation failed")
	}
	if _, err := s.CheckTVCode(ctx, code, ""); err == nil {
		t.Fatal("public code alone must not poll secure TV session")
	}
	if state, err := s.CheckTVCode(ctx, code, secret); err != nil || state["state"] != "PENDING" {
		t.Fatal("authorized polling did not return pending")
	}
	s.tvCodes[code].Status = "ACTIVATED"
	s.tvCodes[code].AccessToken = "test-only-token"
	if _, err := s.CheckTVCode(ctx, code, "incorrect"); err == nil {
		t.Fatal("incorrect secret must not receive or consume tokens")
	}
	if state, err := s.CheckTVCode(ctx, code, secret); err != nil || state["accessToken"] != "test-only-token" {
		t.Fatal("valid poll did not receive activated session")
	}
	if _, err := s.CheckTVCode(ctx, code, secret); err == nil {
		t.Fatal("activated session must be consumed once")
	}
}
