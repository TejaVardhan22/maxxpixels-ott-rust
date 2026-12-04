package backup

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var storageZone = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
var storageHost = regexp.MustCompile(`^([a-z0-9]+\.)?storage\.bunnycdn\.com$`)

type Bunny struct {
	host   string
	zone   string
	key    string
	client *http.Client
}

func NewBunny(host, zone, key, publicZone string) (*Bunny, error) {
	if host == "" {
		host = "storage.bunnycdn.com"
	}
	if !storageHost.MatchString(host) || !storageZone.MatchString(zone) || strings.TrimSpace(key) == "" {
		return nil, errors.New("valid Bunny Storage host, private backup zone and zone access key are required")
	}
	if strings.EqualFold(zone, publicZone) {
		return nil, errors.New("backup storage must use a separate private Bunny zone")
	}
	return &Bunny{host: host, zone: zone, key: key, client: &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

func (b *Bunny) request(ctx context.Context, method, name string, body io.Reader, size int64, digest string) (*http.Response, error) {
	if !IsArchiveName(strings.TrimSuffix(name, ".json")) {
		return nil, errors.New("invalid backup object name")
	}
	u := url.URL{Scheme: "https", Host: b.host, Path: "/" + b.zone + "/postgres/" + name}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("AccessKey", b.key)
	if method == http.MethodPut {
		req.ContentLength = size
		req.Header.Set("Content-Type", "application/octet-stream")
		req.Header.Set("Checksum", strings.ToUpper(digest))
	}
	resp, err := b.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Bunny Storage request failed: %w", err)
	}
	expected := http.StatusOK
	if method == http.MethodPut {
		expected = http.StatusCreated
	}
	if resp.StatusCode != expected {
		resp.Body.Close()
		return nil, fmt.Errorf("Bunny Storage returned HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func (b *Bunny) Upload(ctx context.Context, archive Archive) error {
	for _, file := range []struct{ path, name, digest string }{
		{archive.Path, archive.Manifest.Filename, archive.Manifest.SHA256},
		{archive.Path + ".json", archive.Manifest.Filename + ".json", ""},
	} {
		f, err := os.Open(file.path)
		if err != nil {
			return err
		}
		info, err := f.Stat()
		if err != nil {
			f.Close()
			return err
		}
		digest := file.digest
		if digest == "" {
			h := sha256.New()
			_, copyErr := io.Copy(h, f)
			_, seekErr := f.Seek(0, io.SeekStart)
			if err := errors.Join(copyErr, seekErr); err != nil {
				f.Close()
				return err
			}
			digest = hex.EncodeToString(h.Sum(nil))
		}
		resp, err := b.request(ctx, http.MethodPut, file.name, f, info.Size(), digest)
		f.Close()
		if err != nil {
			return err
		}
		resp.Body.Close()
	}
	return nil
}

func (b *Bunny) Download(ctx context.Context, name string) (*http.Response, error) {
	return b.request(ctx, http.MethodGet, name, nil, 0, "")
}

// Fetch verifies the signed manifest and downloads exactly the authenticated archive size.
func (b *Bunny) Fetch(ctx context.Context, dir, name string, keys []ed25519.PublicKey) (Archive, error) {
	if !IsArchiveName(name) {
		return Archive{}, errors.New("invalid backup filename")
	}
	mres, err := b.Download(ctx, name+".json")
	if err != nil {
		return Archive{}, err
	}
	m, err := readManifest(mres.Body, name, keys)
	mres.Body.Close()
	if err != nil {
		return Archive{}, err
	}
	resp, err := b.Download(ctx, name)
	if err != nil {
		return Archive{}, err
	}
	defer resp.Body.Close()
	if err := ensurePrivateDirectory(dir); err != nil {
		return Archive{}, err
	}
	tmp, err := os.CreateTemp(dir, ".download-")
	if err != nil {
		return Archive{}, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	h := sha256.New()
	size, err := io.CopyN(io.MultiWriter(tmp, h), resp.Body, m.Size)
	var extra [1]byte
	_, end := resp.Body.Read(extra[:])
	if err != nil || end != io.EOF || size != m.Size || !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), m.SHA256) {
		return Archive{}, errors.New("downloaded backup does not match its signed manifest")
	}
	if err := errors.Join(tmp.Sync(), tmp.Close()); err != nil {
		return Archive{}, err
	}
	path := filepath.Join(dir, name)
	if err := os.Link(tmp.Name(), path); err != nil {
		return Archive{}, err
	}
	if err := publishManifest(path, m); err != nil {
		os.Remove(path)
		return Archive{}, err
	}
	return Archive{Path: path, Manifest: m}, nil
}
