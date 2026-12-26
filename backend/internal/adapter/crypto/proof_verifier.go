package cryptoadapter

import (
	"time"

	authapp "kkib/backend/internal/application/auth"
	"kkib/backend/internal/platform/proof"
)

type ProofVerifier struct{}

func (ProofVerifier) Verify(token string, method string, expectedURL string, now time.Time, maxSkew time.Duration, maxJTILen int) (authapp.VerifiedProof, error) {
	verified, err := proof.Verify(token, method, expectedURL, now, maxSkew, maxJTILen)
	if err != nil {
		return authapp.VerifiedProof{}, err
	}
	return authapp.VerifiedProof{Thumbprint: verified.Thumbprint, JTI: verified.JTI}, nil
}

func (ProofVerifier) Thumbprint(rawJWK []byte) (string, error) {
	return proof.Thumbprint(rawJWK)
}
