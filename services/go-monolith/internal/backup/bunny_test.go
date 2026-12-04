package backup

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPrivateBunnyUploadAndVerifiedFetch(t *testing.T) {
	bunny, err := NewBunny("ny.storage.bunnycdn.com", "backup-fixture", "test-access", "public-fixture")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewBunny("", "public-fixture", "test-access", "public-fixture"); err == nil {
		t.Fatal("public media storage was accepted as a backup destination")
	}
	pub, signer, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		t.Fatal(err)
	}
	const sample = "synthetic sample for the backup"
	archive, err := sealArchive(filepath.Join(t.TempDir(), "original"), time.Now(), []age.Recipient{identity.Recipient()}, signer, func(w io.Writer) error {
		_, err := io.WriteString(w, sample)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	objects := map[string][]byte{}
	var uploaded []string
	bunny.client.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Host != "ny.storage.bunnycdn.com" ||
			!strings.HasPrefix(r.URL.Path, "/backup-fixture/postgres/") || r.Header.Get("AccessKey") != "test-access" {
			t.Fatal("wrong private storage request")
		}
		code := http.StatusOK
		if r.Method == http.MethodPut {
			data, err := io.ReadAll(r.Body)
			if err != nil {
				t.Fatal(err)
			}
			h := sha256.Sum256(data)
			if r.Header.Get("Checksum") != strings.ToUpper(hex.EncodeToString(h[:])) || bytes.Contains(data, []byte(sample)) {
				t.Fatal("storage checksum missing or plaintext reached the destination")
			}
			objects[r.URL.Path] = data
			uploaded = append(uploaded, r.URL.Path)
			code = http.StatusCreated
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(bytes.NewReader(objects[r.URL.Path]))}, nil
	})
	ctx := context.Background()
	if err := bunny.Upload(ctx, archive); err != nil {
		t.Fatal(err)
	}
	if len(uploaded) != 2 || !strings.HasSuffix(uploaded[1], ".json") {
		t.Fatal("signed manifest must be published after the archive")
	}
	keys := []ed25519.PublicKey{pub}
	downloaded, err := bunny.Fetch(ctx, filepath.Join(t.TempDir(), "recovery"), archive.Manifest.Filename, keys)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(downloaded.Path, keys, []age.Identity{identity}); err != nil {
		t.Fatal(err)
	}
	objects[uploaded[0]][0] ^= 1
	if _, err := bunny.Fetch(ctx, filepath.Join(t.TempDir(), "tampered"), archive.Manifest.Filename, keys); err == nil {
		t.Fatal("backup download allowed corrupted data")
	}
}
