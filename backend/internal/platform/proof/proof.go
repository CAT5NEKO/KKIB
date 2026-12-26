package proof

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/url"
	"strings"
	"time"
)

var (
	ErrMalformed = errors.New("malformed proof")
	ErrInvalid   = errors.New("invalid proof")
)

type Verified struct {
	Thumbprint string
	JTI        string
	IssuedAt   time.Time
	PublicJWK  json.RawMessage
}

type jwk struct {
	Kty string `json:"kty"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

type header struct {
	Typ string          `json:"typ"`
	Alg string          `json:"alg"`
	JWK json.RawMessage `json:"jwk"`
}

type claims struct {
	HTM string `json:"htm"`
	HTU string `json:"htu"`
	IAT int64  `json:"iat"`
	JTI string `json:"jti"`
}

func Verify(token string, expectedMethod string, expectedURL string, now time.Time, maxSkew time.Duration, maxJTILen int) (Verified, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Verified{}, ErrMalformed
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Verified{}, ErrMalformed
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Verified{}, ErrMalformed
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(signature) != 64 {
		return Verified{}, ErrMalformed
	}
	var h header
	if err := decodeStrict(headerBytes, &h); err != nil {
		return Verified{}, ErrMalformed
	}
	if h.Typ != "dpop+jwt" || h.Alg != "ES256" || len(h.JWK) == 0 {
		return Verified{}, ErrInvalid
	}
	pub, thumbprint, err := parseJWK(h.JWK)
	if err != nil {
		return Verified{}, ErrMalformed
	}
	var c claims
	if err := decodeStrict(payloadBytes, &c); err != nil {
		return Verified{}, ErrMalformed
	}
	if c.HTM != expectedMethod || !sameHTU(c.HTU, expectedURL) {
		return Verified{}, ErrInvalid
	}
	issued := time.Unix(c.IAT, 0).UTC()
	skew := now.Sub(issued)
	if skew > maxSkew || skew < -maxSkew {
		return Verified{}, ErrInvalid
	}
	if c.JTI == "" || len(c.JTI) > maxJTILen {
		return Verified{}, ErrMalformed
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(signature[:32])
	s := new(big.Int).SetBytes(signature[32:])
	if r.Sign() <= 0 || s.Sign() <= 0 || !ecdsa.Verify(pub, digest[:], r, s) {
		return Verified{}, ErrInvalid
	}
	return Verified{
		Thumbprint: thumbprint,
		JTI:        c.JTI,
		IssuedAt:   issued,
		PublicJWK:  h.JWK,
	}, nil
}

func Thumbprint(rawJWK []byte) (string, error) {
	_, thumbprint, err := parseJWK(rawJWK)
	return thumbprint, err
}

func parseJWK(raw []byte) (*ecdsa.PublicKey, string, error) {
	var key jwk
	if err := decodeStrict(raw, &key); err != nil {
		return nil, "", err
	}
	if key.Kty != "EC" || key.Crv != "P-256" {
		return nil, "", ErrMalformed
	}
	xBytes, err := base64.RawURLEncoding.DecodeString(key.X)
	if err != nil || len(xBytes) != 32 {
		return nil, "", ErrMalformed
	}
	yBytes, err := base64.RawURLEncoding.DecodeString(key.Y)
	if err != nil || len(yBytes) != 32 {
		return nil, "", ErrMalformed
	}
	curve := elliptic.P256()
	public := &ecdsa.PublicKey{
		Curve: curve,
		X:     new(big.Int).SetBytes(xBytes),
		Y:     new(big.Int).SetBytes(yBytes),
	}
	if !curve.IsOnCurve(public.X, public.Y) {
		return nil, "", ErrMalformed
	}
	canonical := `{"crv":"P-256","kty":"EC","x":"` + key.X + `","y":"` + key.Y + `"}`
	sum := sha256.Sum256([]byte(canonical))
	return public, base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func sameHTU(actual string, expected string) bool {
	parsedActual, err := url.Parse(actual)
	parsedExpected, errExpected := url.Parse(expected)
	if err != nil || errExpected != nil {
		return false
	}
	if parsedActual.Scheme != parsedExpected.Scheme || parsedActual.Host != parsedExpected.Host {
		return false
	}
	if parsedActual.RawQuery != "" || parsedActual.Fragment != "" {
		return false
	}
	return parsedActual.EscapedPath() == parsedExpected.EscapedPath()
}

func decodeStrict(data []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return ErrMalformed
	}
	return nil
}
