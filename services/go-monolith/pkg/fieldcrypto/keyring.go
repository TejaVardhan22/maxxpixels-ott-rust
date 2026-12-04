// Package fieldcrypto protects sensitive database fields with a rotatable AES-256-GCM keyring.
package fieldcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

const prefix = "maxx:v1:"

var keyIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

type Ring struct {
	active string
	keys   map[string]cipher.AEAD
}

var Fields = map[string][]string{
	"producer_profiles":    {"aadhar_number", "aadhaar_number", "pan_number", "gst_number", "bank_account_number", "bank_name", "ifsc_code", "bank_ifsc"},
	"producer_submissions": {"aadhaar_number", "pan_number", "bank_account_holder", "bank_account_number", "bank_ifsc_code", "bank_name"},
	"marketing_agents":     {"aadhaar_number", "pan_number"},
}

func Load(path string) (*Ring, error) {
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
		return nil, errors.New("field keyring must be a regular file with mode 0600 or stricter")
	}
	var cfg struct {
		Active string            `json:"active"`
		Keys   map[string]string `json:"keys"`
	}
	if err := json.NewDecoder(io.LimitReader(f, 64<<10)).Decode(&cfg); err != nil {
		return nil, errors.New("invalid field keyring JSON")
	}
	r := &Ring{active: cfg.Active, keys: make(map[string]cipher.AEAD, len(cfg.Keys))}
	for id, encoded := range cfg.Keys {
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil || len(raw) != 32 || !keyIDPattern.MatchString(id) {
			clear(raw)
			return nil, errors.New("field keyring must contain named 32-byte base64 keys")
		}
		block, err := aes.NewCipher(raw)
		clear(raw)
		if err != nil {
			return nil, err
		}
		box, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return nil, err
		}
		r.keys[id] = box
	}
	if r.keys[r.active] == nil {
		return nil, errors.New("field keyring active key is missing")
	}
	return r, nil
}

func (r *Ring) ActivePrefix() string { return prefix + r.active + ":" }

func (r *Ring) Seal(table, field, value string) string {
	if value == "" {
		return value
	}
	header := r.ActivePrefix()
	return header + base64.RawStdEncoding.EncodeToString(r.keys[r.active].Seal(nil, nil, []byte(value), []byte(header+table+"."+field)))
}

// Open accepts a versioned ciphertext or a legacy plaintext value during migration.
func (r *Ring) Open(table, field, value string) (string, error) {
	if !strings.HasPrefix(value, "maxx:") {
		return value, nil
	}
	if !strings.HasPrefix(value, prefix) {
		return "", errors.New("unsupported protected field version")
	}
	key, encoded, ok := strings.Cut(strings.TrimPrefix(value, prefix), ":")
	box := r.keys[key]
	if !ok || box == nil {
		return "", errors.New("protected field key is missing from keyring")
	}
	data, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return "", errors.New("invalid protected field ciphertext")
	}
	cleartext, err := box.Open(nil, nil, data, []byte(prefix+key+":"+table+"."+field))
	if err != nil {
		return "", errors.New("protected field failed authentication")
	}
	defer clear(cleartext)
	return string(cleartext), nil
}

func (r *Ring) SealMap(table string, values map[string]interface{}) {
	if r == nil {
		return
	}
	for _, field := range Fields[table] {
		if value, ok := values[field].(string); ok && value != "" {
			values[field] = r.Seal(table, field, value)
		}
	}
}

func (r *Ring) SealString(table, field string, value *string) *string {
	if r == nil || value == nil || *value == "" {
		return value
	}
	out := r.Seal(table, field, *value)
	return &out
}

func WithColumnError(table, field string, err error) error {
	return fmt.Errorf("protected field %s.%s: %w", table, field, err)
}

// WriteRotatedKeyring creates a new keyring file while retaining the previous keys.
func WriteRotatedKeyring(path, active, previous string) error {
	if !keyIDPattern.MatchString(active) {
		return errors.New("invalid key identifier")
	}
	keys := map[string]string{}
	if previous != "" {
		if _, err := Load(previous); err != nil {
			return err
		}
		raw, err := os.ReadFile(previous)
		if err != nil {
			return err
		}
		defer clear(raw)
		var prior struct{ Keys map[string]string }
		if err := json.Unmarshal(raw, &prior); err != nil {
			return errors.New("cannot read prior keyring")
		}
		keys = prior.Keys
	}
	if _, exists := keys[active]; exists {
		return errors.New("new key identifier already exists")
	}
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return err
	}
	defer clear(key[:])
	keys[active] = base64.StdEncoding.EncodeToString(key[:])
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	payload := struct {
		Active string            `json:"active"`
		Keys   map[string]string `json:"keys"`
	}{active, keys}
	encErr := json.NewEncoder(f).Encode(payload)
	if err := errors.Join(encErr, f.Sync(), f.Close()); err != nil {
		_ = os.Remove(path)
		return err
	}
	return nil
}
