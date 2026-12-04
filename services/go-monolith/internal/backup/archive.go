package backup

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"filippo.io/age"
)

var archiveName = regexp.MustCompile(`^maxxpixels-db-[0-9]{8}T[0-9]{6}Z-[a-zA-Z0-9]+\.dump\.age$`)
var databaseName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)

func IsArchiveName(name string) bool { return archiveName.MatchString(name) }

type Manifest struct {
	Version    int             `json:"version"`
	Filename   string          `json:"filename"`
	CreatedAt  time.Time       `json:"createdAt"`
	SnapshotAt time.Time       `json:"snapshotAt"`
	Size       int64           `json:"size"`
	SHA256     string          `json:"sha256"`
	Portable   *PortableFields `json:"portable,omitempty"`
	Signature  string          `json:"signature,omitempty"`
}

type Archive struct {
	Path     string
	Manifest Manifest
}

func (m Manifest) signedBytes() []byte {
	m.Signature = ""
	b, _ := json.Marshal(m)
	return b
}

func ReadRecipients(path string) ([]age.Recipient, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open backup recipient file: %w", err)
	}
	defer f.Close()
	return age.ParseRecipients(io.LimitReader(f, 64<<10))
}

func ReadIdentities(path string) ([]age.Identity, error) {
	raw, err := readPrivateKey(path)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	return age.ParseIdentities(strings.NewReader(string(raw)))
}

func readPrivateKey(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 64<<10 {
		return nil, errors.New("secret key files must be regular private files with mode 0600 or stricter")
	}
	return io.ReadAll(io.LimitReader(f, 64<<10))
}

func ReadSigningKey(path string) (ed25519.PrivateKey, error) {
	raw, err := readPrivateKey(path)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	defer clear(seed)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("invalid backup manifest signing key")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

func ReadVerificationKeys(path string) ([]ed25519.PublicKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var keys []ed25519.PublicKey
	for _, entry := range strings.Fields(string(raw)) {
		key, err := base64.StdEncoding.DecodeString(entry)
		if err != nil || len(key) != ed25519.PublicKeySize {
			return nil, errors.New("invalid backup manifest verification key")
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, errors.New("backup manifest verification key is required")
	}
	return keys, nil
}

func databaseCommand(ctx context.Context, dsn, command string, args ...string) (*exec.Cmd, error) {
	password := ""
	if !databaseName.MatchString(dsn) {
		parsed, err := url.Parse(dsn)
		if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
			return nil, errors.New("database connection must be a PostgreSQL URL or a database name")
		}
		if parsed.User != nil {
			password, _ = parsed.User.Password()
			parsed.User = url.User(parsed.User.Username())
		}
		query := parsed.Query()
		if param := query.Get("password"); param != "" {
			password = param
		}
		query.Del("password")
		parsed.RawQuery = query.Encode()
		dsn = parsed.String()
	}
	cmd := exec.CommandContext(ctx, command, append([]string{"--dbname", dsn}, args...)...)
	for _, env := range os.Environ() {
		if password == "" || !strings.HasPrefix(env, "PGPASSWORD=") {
			cmd.Env = append(cmd.Env, env)
		}
	}
	if password != "" {
		cmd.Env = append(cmd.Env, "PGPASSWORD="+password)
	}
	return cmd, nil
}

func Create(ctx context.Context, dsn, dir string, recipients []age.Recipient, signer ed25519.PrivateKey) (Archive, error) {
	if strings.TrimSpace(dsn) == "" {
		return Archive{}, errors.New("backup database connection is required")
	}
	return sealArchive(dir, time.Now().UTC(), recipients, signer, func(dst io.Writer) error {
		cmd, err := databaseCommand(ctx, dsn, "pg_dump", "--format=custom", "--no-password", "--lock-wait-timeout=15000")
		if err != nil {
			return err
		}
		cmd.Stdout = dst
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("pg_dump failed; confirm tool version, database permissions and RLS backup access: %w", err)
		}
		return nil
	})
}

func ensurePrivateDirectory(dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return errors.New("backup directory must be private and not a symlink")
	}
	return nil
}

// sealArchive writes ciphertext to a private temporary file and publishes the signature last.
func sealArchive(dir string, snapshotAt time.Time, recipients []age.Recipient, signer ed25519.PrivateKey, write func(io.Writer) error) (Archive, error) {
	return sealPortableArchive(dir, snapshotAt, recipients, signer, nil, write)
}

func sealPortableArchive(dir string, snapshotAt time.Time, recipients []age.Recipient, signer ed25519.PrivateKey, portable *PortableFields, write func(io.Writer) error) (Archive, error) {
	if len(recipients) == 0 || len(signer) != ed25519.PrivateKeySize {
		return Archive{}, errors.New("backup recipient and manifest signing key are required")
	}
	if err := ensurePrivateDirectory(dir); err != nil {
		return Archive{}, err
	}
	tmp, err := os.CreateTemp(dir, ".backup-")
	if err != nil {
		return Archive{}, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	digest := sha256.New()
	writer, err := age.Encrypt(io.MultiWriter(tmp, digest), recipients...)
	if err != nil {
		return Archive{}, err
	}
	if err := errors.Join(write(writer), writer.Close(), tmp.Sync()); err != nil {
		return Archive{}, err
	}
	info, err := tmp.Stat()
	if err != nil {
		return Archive{}, err
	}
	created := time.Now().UTC()
	name := "maxxpixels-db-" + snapshotAt.UTC().Format("20060102T150405Z") + "-" + strings.TrimPrefix(filepath.Base(tmp.Name()), ".backup-") + ".dump.age"
	m := Manifest{Version: 1, Filename: name, CreatedAt: created, SnapshotAt: snapshotAt, Size: info.Size(), SHA256: hex.EncodeToString(digest.Sum(nil)), Portable: portable}
	m.Signature = base64.StdEncoding.EncodeToString(ed25519.Sign(signer, m.signedBytes()))
	final := filepath.Join(dir, name)
	if err := os.Link(tmp.Name(), final); err != nil {
		return Archive{}, err
	}
	if err := publishManifest(final, m); err != nil {
		_ = os.Remove(final)
		return Archive{}, err
	}
	return Archive{Path: final, Manifest: m}, nil
}

func publishManifest(path string, manifest Manifest) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".manifest-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := errors.Join(json.NewEncoder(tmp).Encode(manifest), tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	return os.Link(tmp.Name(), path+".json")
}

func readManifest(reader io.Reader, expected string, keys []ed25519.PublicKey) (Manifest, error) {
	var m Manifest
	raw, err := io.ReadAll(io.LimitReader(reader, 16<<10))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, errors.New("cannot read backup manifest")
	}
	digest, _ := hex.DecodeString(m.SHA256)
	if m.Version != 1 || m.Filename != expected || !IsArchiveName(expected) || m.SnapshotAt.IsZero() || m.Size <= 0 || len(digest) != sha256.Size {
		return m, errors.New("invalid backup manifest")
	}
	sig, err := base64.StdEncoding.DecodeString(m.Signature)
	if err != nil {
		return m, errors.New("invalid backup manifest signature")
	}
	for _, key := range keys {
		if ed25519.Verify(key, m.signedBytes(), sig) {
			return m, nil
		}
	}
	return m, errors.New("backup manifest is not signed by a trusted key")
}

func verifiedCiphertext(path string, keys []ed25519.PublicKey) (*os.File, Manifest, error) {
	var m Manifest
	sig, err := os.Open(path + ".json")
	if err != nil {
		return nil, m, err
	}
	defer sig.Close()
	m, err = readManifest(sig, filepath.Base(path), keys)
	if err != nil {
		return nil, m, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, m, err
	}
	digest := sha256.New()
	size, err := io.CopyN(digest, f, m.Size)
	var extra [1]byte
	_, end := f.Read(extra[:])
	if err != nil || end != io.EOF || size != m.Size || !strings.EqualFold(m.SHA256, hex.EncodeToString(digest.Sum(nil))) {
		f.Close()
		return nil, m, errors.New("encrypted backup size or checksum does not match its signed manifest")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil, m, err
	}
	return f, m, nil
}

func Verify(path string, keys []ed25519.PublicKey, identities []age.Identity) (Manifest, error) {
	f, m, err := verifiedCiphertext(path, keys)
	if err != nil {
		return m, err
	}
	defer f.Close()
	reader, err := age.Decrypt(f, identities...)
	if err != nil {
		return m, err
	}
	_, err = io.Copy(io.Discard, reader)
	return m, err
}

func Rotate(path, dir string, keys []ed25519.PublicKey, identities []age.Identity, recipients []age.Recipient, signer ed25519.PrivateKey) (Archive, error) {
	f, original, err := verifiedCiphertext(path, keys)
	if err != nil {
		return Archive{}, err
	}
	defer f.Close()
	reader, err := age.Decrypt(f, identities...)
	if err != nil {
		return Archive{}, err
	}
	return sealPortableArchive(dir, original.SnapshotAt, recipients, signer, original.Portable, func(w io.Writer) error {
		_, err := io.Copy(w, reader)
		return err
	})
}
