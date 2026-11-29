package store

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// The HKDF info of each subkey; a new version gets a new string.
const hashInfo = "wklejam/hash/v1"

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
