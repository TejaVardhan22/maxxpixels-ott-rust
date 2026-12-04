package fieldcrypto

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestFieldEncryptionSurvivesKeyRotation(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "keys-before.json")
	next := filepath.Join(dir, "keys-after.json")
	if err := WriteRotatedKeyring(first, "previous", ""); err != nil {
		t.Fatal(err)
	}
	before, err := Load(first)
	if err != nil {
		t.Fatal(err)
	}
	const table, field, sample = "producer_profiles", "pan_number", "SYNTHETIC-ID"
	ciphertext := before.Seal(table, field, sample)
	if other := before.Seal(table, field, sample); other == ciphertext || strings.Contains(other, sample) {
		t.Fatal("encryption was deterministic or contained plaintext")
	}
	if err := WriteRotatedKeyring(next, "current", first); err != nil {
		t.Fatal(err)
	}
	after, err := Load(next)
	if err != nil {
		t.Fatal(err)
	}
	if value, err := after.Open(table, field, ciphertext); err != nil || value != sample {
		t.Fatalf("previous ciphertext did not decrypt: %v", err)
	}
	if _, err := after.Open(table, "bank_account_number", ciphertext); err == nil {
		t.Fatal("moving the ciphertext to another column did not invalidate it")
	}
	updated := after.Seal(table, field, sample)
	if !strings.HasPrefix(updated, after.ActivePrefix()) {
		t.Fatal("write did not use the new active key")
	}
	if _, err := before.Open(table, field, updated); err == nil {
		t.Fatal("old keyring decrypted data written with the new key")
	}
}
