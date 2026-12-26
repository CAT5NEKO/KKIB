package codes

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

type Hasher struct {
	pepper []byte
}

func NewHasher(pepper []byte) Hasher {
	copied := append([]byte(nil), pepper...)
	return Hasher{pepper: copied}
}

func (h Hasher) Hash(value string) []byte {
	mac := hmac.New(sha256.New, h.pepper)
	mac.Write([]byte(value))
	return mac.Sum(nil)
}

func (h Hasher) Equal(hash []byte, value string) bool {
	expected := h.Hash(value)
	return subtle.ConstantTimeCompare(hash, expected) == 1
}

func (h Hasher) HashHex(value string) string {
	return hex.EncodeToString(h.Hash(value))
}

func GenerateOTP() (string, error) {
	limit := big.NewInt(1_000_000)
	n, err := rand.Int(rand.Reader, limit)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func GenerateToken(bytes int) (string, error) {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

func FormatRecoveryCode(token string) string {
	upper := strings.ToUpper(token)
	if len(upper) <= 4 {
		return upper
	}
	return upper[0:4] + "-" + upper[4:8] + "-" + upper[8:12] + "-" + upper[12:]
}
