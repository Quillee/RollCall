// Package auth holds the admin account's settings and the primitives that
// validate them. Secrets never appear in errors, logs or formatted output.
package auth

import (
	"encoding/base32"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	TOTPPeriod = 30
	TOTPDigits = 6
	// TOTPMinSecretBytes is the shortest decoded secret the loader accepts (RFC 4226 minimum, 128 bits).
	TOTPMinSecretBytes = 16
	SessionKeyMinBytes = 32
	BcryptCost         = 12
	minBcryptCost      = 10
	// maxBcryptCost stops a hand-edited hash from making every login check take minutes.
	maxBcryptCost = 14
)

const (
	envPasswordHash = "ADMIN_PASSWORD_HASH"
	envTOTPSecret   = "ADMIN_TOTP_SECRET"
	envSessionKey   = "SESSION_SECRET"
	envAppEnv       = "APP_ENV"
)

var errMissing = errors.New("not set")

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword reports nil only when password matches hash. bcrypt's
// comparison is constant time.
func VerifyPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func ValidatePasswordHash(s string) error {
	if s == "" {
		return errMissing
	}
	cost, err := bcrypt.Cost([]byte(s))
	if err != nil {
		return errors.New("not a bcrypt hash")
	}
	if cost < minBcryptCost {
		return fmt.Errorf("bcrypt cost %d is below the minimum %d", cost, minBcryptCost)
	}
	if cost > maxBcryptCost {
		return fmt.Errorf("bcrypt cost %d is above the maximum %d", cost, maxBcryptCost)
	}
	// bcrypt.Cost reads only the prefix; a full comparison proves the body decodes.
	if err := bcrypt.CompareHashAndPassword([]byte(s), nil); !errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return errors.New("not a well-formed bcrypt hash")
	}
	return nil
}

// DecodeTOTPSecret decodes a base32 (RFC 4648 standard alphabet) secret.
// Case is ignored and padding is optional; no other characters, including
// whitespace, are accepted.
func DecodeTOTPSecret(s string) ([]byte, error) {
	if s == "" {
		return nil, errMissing
	}
	b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.TrimRight(strings.ToUpper(s), "="))
	if err != nil {
		return nil, errors.New("not valid base32")
	}
	if len(b) < TOTPMinSecretBytes {
		return nil, fmt.Errorf("decodes to %d bytes, need at least %d", len(b), TOTPMinSecretBytes)
	}
	return b, nil
}

// DecodeSessionKey decodes a base64 key in the standard or URL-safe
// alphabet, padded or unpadded.
func DecodeSessionKey(s string) ([]byte, error) {
	if s == "" {
		return nil, errMissing
	}
	var b []byte
	var err error
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err = enc.DecodeString(s); err == nil {
			break
		}
	}
	if err != nil {
		return nil, errors.New("not valid base64")
	}
	if len(b) < SessionKeyMinBytes {
		return nil, fmt.Errorf("decodes to %d bytes, need at least %d", len(b), SessionKeyMinBytes)
	}
	return b, nil
}

type Config struct {
	PasswordHash string
	TOTPSecret   []byte
	SessionKey   []byte
	// Development drops the Secure cookie flag. Only APP_ENV=development enables it.
	Development bool
}

// LoadConfig reads the admin settings and reports every missing or malformed
// variable by name, never by value.
func LoadConfig(getenv func(string) string) (Config, error) {
	var cfg Config
	var errs []error
	check := func(name string, err error) {
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
		}
	}

	cfg.PasswordHash = getenv(envPasswordHash)
	check(envPasswordHash, ValidatePasswordHash(cfg.PasswordHash))

	var err error
	cfg.TOTPSecret, err = DecodeTOTPSecret(getenv(envTOTPSecret))
	check(envTOTPSecret, err)

	cfg.SessionKey, err = DecodeSessionKey(getenv(envSessionKey))
	check(envSessionKey, err)

	cfg.Development = getenv(envAppEnv) == "development"

	if len(errs) > 0 {
		return Config{}, errors.Join(errs...)
	}
	return cfg, nil
}

func (c Config) String() string {
	return fmt.Sprintf("auth.Config{PasswordHash:[redacted] TOTPSecret:[redacted] SessionKey:[redacted] Development:%t}", c.Development)
}

func (c Config) GoString() string { return c.String() }

// Format routes every verb (%v, %+v, %#v, %s, %x, ...) through String so no
// verb can print the raw fields.
func (c Config) Format(f fmt.State, _ rune) { fmt.Fprint(f, c.String()) }

func (c Config) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"development": c.Development})
}

func (c Config) LogValue() slog.Value {
	return slog.GroupValue(slog.Bool("development", c.Development))
}
