package auth

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

var (
	secret20  = []byte("0123456789abcdefghij")
	totpValid = base32.StdEncoding.EncodeToString(secret20)
	key32     = []byte("0123456789abcdef0123456789abcdef")
	keyValid  = base64.StdEncoding.EncodeToString(key32)
)

func lowCostHash(t *testing.T, cost int) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte("hunter2"), cost)
	if err != nil {
		t.Fatal(err)
	}
	return string(h)
}

func TestHashPasswordRoundTrips(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("correct horse battery staple")); err != nil {
		t.Errorf("hash does not verify: %v", err)
	}
	if cost, _ := bcrypt.Cost([]byte(hash)); cost != BcryptCost {
		t.Errorf("cost = %d, want %d", cost, BcryptCost)
	}
	if err := ValidatePasswordHash(hash); err != nil {
		t.Errorf("ValidatePasswordHash rejects HashPassword output: %v", err)
	}
}

func TestVerifyPassword(t *testing.T) {
	hash := lowCostHash(t, 10)
	if err := VerifyPassword(hash, "hunter2"); err != nil {
		t.Errorf("VerifyPassword(right password) = %v, want nil", err)
	}
	if err := VerifyPassword(hash, "hunter3"); err == nil {
		t.Error("VerifyPassword(wrong password) = nil, want an error")
	}
	if err := VerifyPassword("not-a-hash", "hunter2"); err == nil {
		t.Error("VerifyPassword(malformed hash) = nil, want an error")
	}
}

func TestHashPasswordRejectsOverlongInput(t *testing.T) {
	if _, err := HashPassword(strings.Repeat("a", 73)); err == nil {
		t.Error("HashPassword(73 bytes) = nil error, want bcrypt's length error")
	}
}

func TestValidatePasswordHash(t *testing.T) {
	tests := []struct {
		name  string
		input string
		ok    bool
	}{
		{"cost 10", lowCostHash(t, 10), true},
		{"empty", "", false},
		{"not bcrypt", "plaintext-password", false},
		{"truncated", lowCostHash(t, 10)[:20], false},
		{"cost too low", lowCostHash(t, 4), false},
		{"cost too high", strings.Replace(lowCostHash(t, 10), "$10$", "$31$", 1), false},
		{"malformed body", "$2a$10$" + strings.Repeat("!", 53), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidatePasswordHash(tc.input)
			if (err == nil) != tc.ok {
				t.Fatalf("ValidatePasswordHash = %v, want ok=%v", err, tc.ok)
			}
			if err != nil && tc.input != "" && strings.Contains(err.Error(), tc.input) {
				t.Errorf("error echoes the value: %v", err)
			}
		})
	}
}

func TestDecodeTOTPSecret(t *testing.T) {
	unpadded := strings.TrimRight(base32.StdEncoding.EncodeToString(secret20[:16]), "=")
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{"padded", base32.StdEncoding.EncodeToString(secret20[:16]), secret20[:16]},
		{"unpadded", unpadded, secret20[:16]},
		{"lowercase", strings.ToLower(totpValid), secret20},
		{"empty", "", nil},
		{"bad chars", "ABCDEFGH1890ABCDEFGHABCDEFGH", nil},
		{"surrounding space", " " + totpValid + " ", nil},
		{"too short", base32.StdEncoding.EncodeToString(secret20[:15]), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeTOTPSecret(tc.input)
			if tc.want == nil {
				if err == nil {
					t.Fatalf("DecodeTOTPSecret(%q) = %x, want error", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeTOTPSecret(%q): %v", tc.input, err)
			}
			if string(got) != string(tc.want) {
				t.Errorf("got %x, want %x", got, tc.want)
			}
		})
	}
}

func TestDecodedTOTPSecretWorksWithTheOTPLibrary(t *testing.T) {
	secret, err := DecodeTOTPSecret(totpValid)
	if err != nil {
		t.Fatal(err)
	}
	opts := totp.ValidateOpts{Period: TOTPPeriod, Digits: otp.Digits(TOTPDigits), Algorithm: otp.AlgorithmSHA1}
	now := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	encoded := base32.StdEncoding.EncodeToString(secret)
	code, err := totp.GenerateCodeCustom(encoded, now, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != TOTPDigits {
		t.Errorf("code %q has %d digits, want %d", code, len(code), TOTPDigits)
	}
	ok, err := totp.ValidateCustom(code, encoded, now, opts)
	if err != nil || !ok {
		t.Errorf("ValidateCustom = %v, %v; want true", ok, err)
	}
}

func TestDecodeSessionKey(t *testing.T) {
	key := make([]byte, 33)
	for i := range key {
		key[i] = byte(250 + i%6) // forces '+'/'/' vs '-'/'_' differences
	}
	tests := []struct {
		name  string
		input string
		want  []byte
	}{
		{"std padded", base64.StdEncoding.EncodeToString(key32), key32},
		{"std raw", base64.RawStdEncoding.EncodeToString(key32), key32},
		{"url padded", base64.URLEncoding.EncodeToString(key), key},
		{"url raw", base64.RawURLEncoding.EncodeToString(key), key},
		{"std with symbols", base64.StdEncoding.EncodeToString(key), key},
		{"empty", "", nil},
		{"bad chars", strings.Repeat("!", 44), nil},
		{"too short", base64.StdEncoding.EncodeToString(key32[:31]), nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DecodeSessionKey(tc.input)
			if tc.want == nil {
				if err == nil {
					t.Fatalf("DecodeSessionKey(%q) = %x, want error", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("DecodeSessionKey(%q): %v", tc.input, err)
			}
			if string(got) != string(tc.want) {
				t.Errorf("got %x, want %x", got, tc.want)
			}
		})
	}
}

func validEnv(t *testing.T) map[string]string {
	return map[string]string{
		"ADMIN_PASSWORD_HASH": lowCostHash(t, 10),
		"ADMIN_TOTP_SECRET":   totpValid,
		"SESSION_SECRET":      keyValid,
		"APP_ENV":             "",
	}
}

func getenv(env map[string]string) func(string) string {
	return func(k string) string { return env[k] }
}

func TestLoadConfigAcceptsValidSettings(t *testing.T) {
	env := validEnv(t)
	cfg, err := LoadConfig(getenv(env))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PasswordHash != env["ADMIN_PASSWORD_HASH"] {
		t.Error("PasswordHash not loaded")
	}
	if string(cfg.TOTPSecret) != string(secret20) {
		t.Errorf("TOTPSecret = %x, want %x", cfg.TOTPSecret, secret20)
	}
	if string(cfg.SessionKey) != string(key32) {
		t.Errorf("SessionKey = %x, want %x", cfg.SessionKey, key32)
	}
	if cfg.Development {
		t.Error("Development = true with APP_ENV unset, want production")
	}
}

func TestLoadConfigDevelopmentFlag(t *testing.T) {
	for appEnv, want := range map[string]bool{
		"development": true,
		"":            false,
		"production":  false,
		"Development": false,
		"dev":         false,
	} {
		env := validEnv(t)
		env["APP_ENV"] = appEnv
		cfg, err := LoadConfig(getenv(env))
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Development != want {
			t.Errorf("APP_ENV=%q: Development = %v, want %v", appEnv, cfg.Development, want)
		}
	}
}

func TestLoadConfigReportsEachBadVariableByName(t *testing.T) {
	malformed := map[string]string{
		"ADMIN_PASSWORD_HASH": "not-a-bcrypt-hash-sekrit",
		"ADMIN_TOTP_SECRET":   "SEKRIT1SEKRIT1SEKRIT1",
		"SESSION_SECRET":      "c2VrcmV0LXRvby1zaG9ydA==",
	}
	for name, bad := range malformed {
		for _, kind := range []string{"missing", "malformed"} {
			t.Run(kind+" "+name, func(t *testing.T) {
				env := validEnv(t)
				env[name] = ""
				if kind == "malformed" {
					env[name] = bad
				}
				_, err := LoadConfig(getenv(env))
				if err == nil {
					t.Fatal("LoadConfig = nil error")
				}
				msg := err.Error()
				if !strings.Contains(msg, name) {
					t.Errorf("error %q does not name %s", msg, name)
				}
				if kind == "malformed" && strings.Contains(msg, bad) {
					t.Errorf("error %q leaks the value", msg)
				}
				for other := range malformed {
					if other != name && strings.Contains(msg, other) {
						t.Errorf("error %q blames valid %s", msg, other)
					}
				}
			})
		}
	}
}

func TestLoadConfigReportsAllProblemsAtOnce(t *testing.T) {
	_, err := LoadConfig(getenv(map[string]string{}))
	if err == nil {
		t.Fatal("LoadConfig = nil error")
	}
	for _, name := range []string{"ADMIN_PASSWORD_HASH", "ADMIN_TOTP_SECRET", "SESSION_SECRET"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error %q does not name %s", err, name)
		}
	}
}

func TestConfigFormattingRedactsSecrets(t *testing.T) {
	cfg, err := LoadConfig(getenv(validEnv(t)))
	if err != nil {
		t.Fatal(err)
	}
	leaks := []string{
		cfg.PasswordHash,
		string(cfg.TOTPSecret),
		string(cfg.SessionKey),
		fmt.Sprintf("%v", cfg.TOTPSecret),
		fmt.Sprintf("%v", cfg.SessionKey),
		fmt.Sprintf("%x", cfg.TOTPSecret),
		fmt.Sprintf("%x", cfg.SessionKey),
		strings.Trim(fmt.Sprintf("%d", cfg.TOTPSecret), "[]"),
		strings.Trim(fmt.Sprintf("%d", cfg.SessionKey), "[]"),
		base64.StdEncoding.EncodeToString(cfg.TOTPSecret),
		base64.StdEncoding.EncodeToString(cfg.SessionKey),
	}
	jsonOut, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range leaks {
		if strings.Contains(string(jsonOut), leak) {
			t.Errorf("json.Marshal leaks a secret: %s", jsonOut)
		}
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d", "%q"} {
		for _, subject := range []any{cfg, &cfg} {
			out := fmt.Sprintf(verb, subject)
			for _, leak := range leaks {
				if strings.Contains(out, leak) {
					t.Errorf("%s of %T leaks a secret: %s", verb, subject, out)
				}
			}
		}
	}
	if out := fmt.Sprintf("%+v", cfg); !strings.Contains(out, "Development:false") {
		t.Errorf("%%+v = %s, want it to show Development", out)
	}
}
