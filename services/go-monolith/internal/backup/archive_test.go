package backup

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
)

func TestArchiveVerificationAndRotation(t *testing.T) {
	public, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	first, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	second, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "backups")
	snapshot := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	const fixture = "synthetic PostgreSQL dump fixture"
	original, err := sealArchive(dir, snapshot, []age.Recipient{first.Recipient()}, signer, func(w io.Writer) error {
		_, err := io.WriteString(w, fixture)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	keys := []ed25519.PublicKey{public}
	if _, err := Verify(original.Path, keys, []age.Identity{first}); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(original.Path, keys, []age.Identity{second}); err == nil {
		t.Fatal("incorrect restore identity decrypted the archive")
	}
	rotated, err := Rotate(original.Path, dir, keys, []age.Identity{first}, []age.Recipient{second.Recipient()}, signer)
	if err != nil {
		t.Fatal(err)
	}
	if !rotated.Manifest.SnapshotAt.Equal(snapshot) || rotated.Path == original.Path {
		t.Fatalf("rotation changed the snapshot date or replaced the original archive")
	}
	if _, err := Verify(rotated.Path, keys, []age.Identity{second}); err != nil {
		t.Fatal(err)
	}
	f, m, err := verifiedCiphertext(rotated.Path, keys)
	if err != nil || !strings.Contains(m.Filename, "20260102T030405Z") {
		t.Fatalf("invalid rotated archive: %v", err)
	}
	decrypted, err := age.Decrypt(f, second)
	if err != nil {
		t.Fatal(err)
	}
	cleartext, err := io.ReadAll(decrypted)
	f.Close()
	if err != nil || string(cleartext) != fixture {
		t.Fatalf("rotation did not preserve archive contents")
	}

	f, err = os.OpenFile(rotated.Path, os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("invalid suffix"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err := Verify(rotated.Path, keys, []age.Identity{second}); err == nil {
		t.Fatal("modified backup passed verification")
	}
}

func TestRestoreRequiresExplicitDestination(t *testing.T) {
	if _, err := Restore(context.Background(), "missing", "", nil, nil); err == nil {
		t.Fatal("restore accepted an implicit database")
	}
}
