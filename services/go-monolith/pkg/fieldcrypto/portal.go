package fieldcrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

// PortalCipher preserves the existing authenticator credential format.
func PortalCipher(key string) (cipher.AEAD, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(key))
	defer clear(raw)
	if err != nil || len(raw) != 32 {
		return nil, errors.New("a valid portal authenticator encryption key is required")
	}
	block, err := aes.NewCipher(raw)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func PortalCredentialAAD(userID int64) []byte {
	return fmt.Appendf(nil, "portal-totp:credential:%d", userID)
}
