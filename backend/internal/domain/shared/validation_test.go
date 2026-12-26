package shared

import "testing"

func TestValidUUID(t *testing.T) {
	if !ValidUUID("3f5c2f4e-7b3a-4f2e-9c1d-123456789abc") {
		t.Fatal("ValidUUID(valid) = false")
	}
	for _, value := range []string{
		"",
		"not-a-uuid",
		"3f5c2f4e7b3a4f2e9c1d123456789abc",
		"3f5c2f4e-7b3a-4f2e-9c1d-123456789abg",
		"3f5c2f4e-7b3a-4f2e-9c1d-123456789abc-extra",
	} {
		if ValidUUID(value) {
			t.Fatalf("ValidUUID(%q) = true", value)
		}
	}
}

func TestValidateUUIDReturnsValidationError(t *testing.T) {
	if err := ValidateUUID("id", "invalid"); err == nil {
		t.Fatal("ValidateUUID(invalid) error = nil")
	}
	if err := ValidateUUID("id", "3f5c2f4e-7b3a-4f2e-9c1d-123456789abc"); err != nil {
		t.Fatalf("ValidateUUID(valid) error = %v", err)
	}
}
