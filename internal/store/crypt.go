package store

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// The HKDF info of each subkey; a new version gets a new string.
const (
	hashInfo  = "wklejam/hash/v1"
	imageInfo = "wklejam/images/v1"
)

// imageVersion is the first byte of an image file, followed by AES-256-GCM's
// 12-byte random nonce and the ciphertext with its tag.
const imageVersion = 1

var errImageFormat = errors.New("image file is not in a known format")

// subkey derives an independent 32-byte key for one use from the database key.
func subkey(key []byte, info string) ([]byte, error) {
	return hkdf.Key(sha256.New, key, nil, info, KeySize)
}

// hash is the dedupe hash of an item's content. Keyed, so that a guessed text
// can't be checked against a copy of the database.
func (s *Store) hash(kind Kind, content []byte) string {
	m := hmac.New(sha256.New, s.hashKey)
	m.Write([]byte(kind))
	m.Write([]byte{0})
	m.Write(content)
	return hex.EncodeToString(m.Sum(nil))
}

func imageCipher(key []byte) (cipher.AEAD, error) {
	b, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(b)
}

// sealImage encrypts png as the file name; the name is the AAD, so a file
// moved to another item's name does not open.
func sealImage(c cipher.AEAD, name string, png []byte) []byte {
	return c.Seal([]byte{imageVersion}, nil, png, []byte(name))
}

func openImage(c cipher.AEAD, name string, data []byte) ([]byte, error) {
	if len(data) == 0 || data[0] != imageVersion {
		return nil, errImageFormat
	}
	png, err := c.Open(nil, nil, data[1:], []byte(name))
	if err != nil {
		return nil, fmt.Errorf("image %s: %w", name, err)
	}
	return png, nil
}
