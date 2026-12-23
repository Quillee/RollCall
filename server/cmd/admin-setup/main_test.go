package main

import (
	"bytes"
	"encoding/base32"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"rollc/internal/auth"
)

const testPassword = "correct horse battery staple"

var testLabels = Labels{Issuer: "RollCall", Account: "admin"}

// fixedRandom returns a reader with more bytes than any sane secret needs, derived from seed.
func fixedRandom(seed byte) *bytes.Reader {
	b := make([]byte, 4096)
	for i := range b {
		b[i] = seed + byte(i*31)
	}
	return bytes.NewReader(b)
}

func generate(t *testing.T) Setup {
	t.Helper()
	s, err := Generate(testPassword, fixedRandom(1), testLabels)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	return s
}

func decodeBase32(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.TrimRight(strings.ToUpper(s), "="))
	if err != nil {
		t.Fatalf("decode base32 %q: %v", s, err)
	}
	return b
}

func TestGeneratedHashVerifiesAgainstThePassword(t *testing.T) {
	s := generate(t)

	if err := auth.VerifyPassword(s.PasswordHash, testPassword); err != nil {
		t.Errorf("VerifyPassword(hash, password) = %v, want nil", err)
	}
	if err := auth.VerifyPassword(s.PasswordHash, testPassword+"x"); err == nil {
		t.Error("VerifyPassword(hash, other password) = nil, want a mismatch")
	}
	if strings.Contains(s.PasswordHash, testPassword) {
		t.Error("PasswordHash contains the plain password")
	}
}

func TestGeneratedSecretsPassTheServersStartupChecks(t *testing.T) {
	s := generate(t)
	env := map[string]string{
		"ADMIN_PASSWORD_HASH": s.PasswordHash,
		"ADMIN_TOTP_SECRET":   s.TOTPSecret,
		"SESSION_SECRET":      s.SessionSecret,
	}

	if _, err := auth.LoadConfig(func(k string) string { return env[k] }); err != nil {
		t.Errorf("auth.LoadConfig rejects the generated values: %v", err)
	}
}

func TestURICarriesTheAgreedTOTPParameters(t *testing.T) {
	s := generate(t)

	key, err := otp.NewKeyFromURL(s.OTPAuthURI)
	if err != nil {
		t.Fatalf("OTPAuthURI %q does not parse: %v", s.OTPAuthURI, err)
	}
	if key.Type() != "totp" {
		t.Errorf("type = %q, want totp", key.Type())
	}
	if key.Period() != auth.TOTPPeriod {
		t.Errorf("period = %d, want %d", key.Period(), auth.TOTPPeriod)
	}
	if key.Digits() != otp.DigitsSix {
		t.Errorf("digits = %v, want 6", key.Digits())
	}
	if key.Algorithm() != otp.AlgorithmSHA1 {
		t.Errorf("algorithm = %v, want SHA1", key.Algorithm())
	}
	if key.Issuer() != testLabels.Issuer {
		t.Errorf("issuer = %q, want %q", key.Issuer(), testLabels.Issuer)
	}
	if key.AccountName() != testLabels.Account {
		t.Errorf("account = %q, want %q", key.AccountName(), testLabels.Account)
	}
	if !bytes.Equal(decodeBase32(t, key.Secret()), decodeBase32(t, s.TOTPSecret)) {
		t.Errorf("URI secret %q differs from TOTPSecret %q", key.Secret(), s.TOTPSecret)
	}
}

func TestCodesFromTheGeneratedSecretValidate(t *testing.T) {
	s := generate(t)
	opts := totp.ValidateOpts{Period: auth.TOTPPeriod, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1}
	at := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	code, err := totp.GenerateCodeCustom(s.TOTPSecret, at, opts)
	if err != nil {
		t.Fatalf("GenerateCodeCustom with TOTPSecret: %v", err)
	}
	ok, err := totp.ValidateCustom(code, s.TOTPSecret, at, opts)
	if err != nil || !ok {
		t.Errorf("ValidateCustom(code) = %v, %v; want true, nil", ok, err)
	}
}

func TestSecretsComeOnlyFromTheGivenRandomSource(t *testing.T) {
	a, err := Generate(testPassword, fixedRandom(1), testLabels)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Generate(testPassword, fixedRandom(1), testLabels)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Generate(testPassword, fixedRandom(2), testLabels)
	if err != nil {
		t.Fatal(err)
	}

	if a.TOTPSecret != b.TOTPSecret || a.SessionSecret != b.SessionSecret {
		t.Error("the same random source gave different secrets, want them derived only from the reader")
	}
	if a.TOTPSecret == c.TOTPSecret || a.SessionSecret == c.SessionSecret {
		t.Error("different random sources gave the same secret")
	}
}

func TestTOTPSecretAndSessionSecretAreIndependent(t *testing.T) {
	s := generate(t)
	totpBytes := decodeBase32(t, s.TOTPSecret)
	if strings.Contains(s.SessionSecret, s.TOTPSecret) || bytes.Contains([]byte(s.SessionSecret), totpBytes) {
		t.Error("SESSION_SECRET reuses the TOTP secret, want separate random bytes")
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("entropy unavailable") }

func TestGenerateFailsWhenRandomnessFails(t *testing.T) {
	generate(t) // a good source must succeed, or failing on a bad one proves nothing
	tests := map[string]func() Setup{
		"reader errors": func() Setup {
			s, err := Generate(testPassword, failingReader{}, testLabels)
			if err == nil {
				t.Error("Generate(failing reader) = nil error")
			}
			return s
		},
		"reader runs short": func() Setup {
			s, err := Generate(testPassword, bytes.NewReader(make([]byte, 8)), testLabels)
			if err == nil {
				t.Error("Generate(8-byte reader) = nil error")
			}
			return s
		},
	}
	for name, run := range tests {
		t.Run(name, func(t *testing.T) {
			if s := run(); s != (Setup{}) {
				t.Errorf("Generate returned a partial result on error: %+v", s)
			}
		})
	}
}

func TestGenerateRejectsUnusablePasswords(t *testing.T) {
	generate(t) // a good password must succeed, or rejecting bad ones proves nothing
	for name, pw := range map[string]string{
		"empty":               "",
		"over bcrypt's limit": strings.Repeat("a", 73),
	} {
		t.Run(name, func(t *testing.T) {
			s, err := Generate(pw, fixedRandom(1), testLabels)
			if err == nil {
				t.Errorf("Generate(%s) = nil error, want a rejection", name)
			}
			if s != (Setup{}) {
				t.Errorf("Generate returned a partial result on error: %+v", s)
			}
		})
	}
}
