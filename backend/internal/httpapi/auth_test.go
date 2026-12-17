package httpapi

import (
	"testing"
	"time"
)

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := hashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !verifyPassword("correct horse battery staple", hash) {
		t.Fatal("expected valid password")
	}
	if verifyPassword("wrong password", hash) {
		t.Fatal("accepted invalid password")
	}
}

func TestTOTPValidationWindow(t *testing.T) {
	secret := "JBSWY3DPEHPK3PXP"
	now := time.Unix(1_700_000_000, 0)
	code := totpCode(secret, now)
	if code == "" || !validateTOTP(secret, code, now) {
		t.Fatal("expected generated code to validate")
	}
	if validateTOTP(secret, "000000", now) && code != "000000" {
		t.Fatal("accepted invalid code")
	}
}

func TestSecretEncryption(t *testing.T) {
	api := &API{config: Config{AppSecret: "01234567890123456789012345678901"}}
	encrypted, err := api.encryptSecret([]byte("secret"))
	if err != nil {
		t.Fatal(err)
	}
	plain, err := api.decryptSecret(encrypted)
	if err != nil || string(plain) != "secret" {
		t.Fatalf("round trip failed: %v", err)
	}
}
