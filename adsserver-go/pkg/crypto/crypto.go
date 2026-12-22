package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type TrackingToken struct {
	TenantID       string `json:"tid"`
	CampaignID     string `json:"cid"`
	AdGroupID      string `json:"gid"`
	CreativeID     string `json:"crid"`
	PublisherID    string `json:"pid"`
	PlacementID    string `json:"plid"`
	PropertyID     string `json:"prid"`
	RequestID      string `json:"rid"`
	UserKey        string `json:"uk,omitempty"`
	Cost           string `json:"c"`
	Revenue        string `json:"r"`
	DestinationURL string `json:"durl,omitempty"`
	ExpiresAt      int64  `json:"exp"`
}

// DeriveKey derives a 32-byte key from a secret string.
func DeriveKey(secret string) []byte {
	hasher := sha256.New()
	hasher.Write([]byte(secret))
	return hasher.Sum(nil)
}

// EncryptAndSignToken serializes the token to JSON and encrypts it using AES-GCM.
func EncryptAndSignToken(token *TrackingToken, key []byte) (string, error) {
	plaintext, err := json.Marshal(token)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.RawURLEncoding.EncodeToString(ciphertext), nil
}

// DecryptAndVerifyToken decrypts the base64url encoded token and deserializes it.
func DecryptAndVerifyToken(tokenStr string, key []byte) (*TrackingToken, error) {
	ciphertext, err := base64.RawURLEncoding.DecodeString(tokenStr)
	if err != nil {
		return nil, fmt.Errorf("decode error: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, encryptedPayload := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, encryptedPayload, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypt error: %w", err)
	}

	var token TrackingToken
	if err := json.Unmarshal(plaintext, &token); err != nil {
		return nil, err
	}

	return &token, nil
}
