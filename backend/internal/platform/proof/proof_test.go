package proof

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

const testURL = "https://app.example.com/api/entries"

type tokenInput struct {
	private     *ecdsa.PrivateKey
	method      string
	url         string
	iat         int64
	jti         string
	typ         string
	alg         string
	extraClaim  string
	extraHeader string
}

func signToken(t *testing.T, input tokenInput) string {
	t.Helper()
	if input.typ == "" {
		input.typ = "dpop+jwt"
	}
	if input.alg == "" {
		input.alg = "ES256"
	}
	public := input.private.PublicKey
	x := base64.RawURLEncoding.EncodeToString(public.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(public.Y.FillBytes(make([]byte, 32)))
	jwkJSON, err := json.Marshal(map[string]string{"kty": "EC", "crv": "P-256", "x": x, "y": y})
	if err != nil {
		t.Fatalf("marshal jwk: %v", err)
	}
	headerMap := map[string]any{"typ": input.typ, "alg": input.alg, "jwk": json.RawMessage(jwkJSON)}
	if input.extraHeader != "" {
		headerMap["extra"] = input.extraHeader
	}
	payloadMap := map[string]any{"htm": input.method, "htu": input.url, "iat": input.iat, "jti": input.jti}
	if input.extraClaim != "" {
		payloadMap["extra"] = input.extraClaim
	}
	headerJSON, err := json.Marshal(headerMap)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	payloadJSON, err := json.Marshal(payloadMap)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerJSON) + "." + base64.RawURLEncoding.EncodeToString(payloadJSON)
	digest := sha256.Sum256([]byte(signingInput))
	r, s, err := ecdsa.Sign(rand.Reader, input.private, digest[:])
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	signature := append(r.FillBytes(make([]byte, 32)), s.FillBytes(make([]byte, 32))...)
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature)
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	return key
}

func TestVerifyAcceptsValidProof(t *testing.T) {
	now := time.Unix(1766700000, 0).UTC()
	key := newKey(t)
	token := signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Unix(), jti: "jti-1"})
	verified, err := Verify(token, "POST", testURL, now, 60*time.Second, 128)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if verified.JTI != "jti-1" {
		t.Fatalf("JTI = %q", verified.JTI)
	}
	if verified.Thumbprint == "" {
		t.Fatal("Thumbprint empty")
	}
}

func TestVerifyRejectsInvalidCases(t *testing.T) {
	now := time.Unix(1766700000, 0).UTC()
	key := newKey(t)
	otherKey := newKey(t)
	tests := []struct {
		name   string
		token  string
		method string
		url    string
		now    time.Time
		want   error
	}{
		{name: "wrong method", token: signToken(t, tokenInput{private: key, method: "GET", url: testURL, iat: now.Unix(), jti: "a"}), method: "POST", url: testURL, now: now, want: ErrInvalid},
		{name: "wrong url", token: signToken(t, tokenInput{private: key, method: "POST", url: "https://app.example.com/api/other", iat: now.Unix(), jti: "b"}), method: "POST", url: testURL, now: now, want: ErrInvalid},
		{name: "expired", token: signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Add(-61 * time.Second).Unix(), jti: "c"}), method: "POST", url: testURL, now: now, want: ErrInvalid},
		{name: "future", token: signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Add(61 * time.Second).Unix(), jti: "d"}), method: "POST", url: testURL, now: now, want: ErrInvalid},
		{name: "unknown claim", token: signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Unix(), jti: "e", extraClaim: "x"}), method: "POST", url: testURL, now: now, want: ErrMalformed},
		{name: "unknown header", token: signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Unix(), jti: "f", extraHeader: "x"}), method: "POST", url: testURL, now: now, want: ErrMalformed},
		{name: "alg none", token: signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Unix(), jti: "g", alg: "none"}), method: "POST", url: testURL, now: now, want: ErrInvalid},
		{name: "wrong type", token: signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Unix(), jti: "h", typ: "JWT"}), method: "POST", url: testURL, now: now, want: ErrInvalid},
		{name: "malformed", token: "abc.def", method: "POST", url: testURL, now: now, want: ErrMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Verify(tt.token, tt.method, tt.url, tt.now, 60*time.Second, 128)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
	valid := signToken(t, tokenInput{private: key, method: "POST", url: testURL, iat: now.Unix(), jti: "i"})
	if _, err := Verify(valid, "POST", testURL, now, 60*time.Second, 128); err != nil {
		t.Fatalf("valid proof error = %v", err)
	}
	dot := strings.LastIndex(valid, ".")
	signaturePart := valid[dot+1:]
	signatureBytes, err := base64.RawURLEncoding.DecodeString(signaturePart)
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}
	signatureBytes[0] ^= 1
	tampered := valid[:dot+1] + base64.RawURLEncoding.EncodeToString(signatureBytes)
	if _, err := Verify(tampered, "POST", testURL, now, 60*time.Second, 128); !errors.Is(err, ErrInvalid) {
		t.Fatalf("tampered signature error = %v, want ErrInvalid", err)
	}
	otherToken := signToken(t, tokenInput{private: otherKey, method: "POST", url: testURL, iat: now.Unix(), jti: "j"})
	if _, err := Verify(otherToken, "POST", testURL, now, 60*time.Second, 128); err != nil {
		t.Fatalf("other key token should be valid independently: %v", err)
	}
}

func TestVerifyRejectsQueryAndFragmentInHTU(t *testing.T) {
	now := time.Unix(1766700000, 0).UTC()
	key := newKey(t)
	for _, rawURL := range []string{testURL + "?x=1", testURL + "#frag"} {
		token := signToken(t, tokenInput{private: key, method: "POST", url: rawURL, iat: now.Unix(), jti: "q"})
		if _, err := Verify(token, "POST", testURL, now, 60*time.Second, 128); !errors.Is(err, ErrInvalid) {
			t.Fatalf("rawURL=%q error = %v, want ErrInvalid", rawURL, err)
		}
	}
}

func TestThumbprintIsStable(t *testing.T) {
	key := newKey(t)
	x := base64.RawURLEncoding.EncodeToString(key.PublicKey.X.FillBytes(make([]byte, 32)))
	y := base64.RawURLEncoding.EncodeToString(key.PublicKey.Y.FillBytes(make([]byte, 32)))
	raw := []byte(`{"kty":"EC","crv":"P-256","x":"` + x + `","y":"` + y + `"}`)
	first, err := Thumbprint(raw)
	if err != nil {
		t.Fatalf("Thumbprint() error = %v", err)
	}
	second, err := Thumbprint(raw)
	if err != nil || first != second {
		t.Fatalf("Thumbprint unstable: %q %q %v", first, second, err)
	}
}
