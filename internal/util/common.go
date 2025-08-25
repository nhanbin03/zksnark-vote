package util

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

func EnsureDir(p string) error {
	return os.MkdirAll(p, 0o755)
}

func WriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func ReadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func RandElement() (fr.Element, error) {
	var e fr.Element
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return e, err
	}
	e.SetBytes(b)
	return e, nil
}

func HexToElem(s string) (fr.Element, error) {
	var e fr.Element
	b, err := hex.DecodeString(s)
	if err != nil {
		return e, err
	}
	if len(b) > 32 {
		return e, fmt.Errorf("too many bytes for fr element")
	}
	// left-pad
	p := make([]byte, 32)
	copy(p[32-len(b):], b)
	e.SetBytes(p)
	return e, nil
}

// ElemToHex encodes an fr.Element as 0x-prefixed hex (big-endian).
func ElemToHex(e fr.Element) string {
	b := e.Bytes()
	return hex.EncodeToString(b[:])
}
