// Command admin-setup generates the admin account's secrets for the server's
// environment. It is a separate binary; the web server never imports it.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const todo = "TODO(you) 02: generate the admin secrets. See prd/bgg_prices/admin-account/02.01-admin-setup-command.md"

// Labels name the TOTP entry as 1Password shows it.
type Labels struct {
	Issuer  string
	Account string
}

// Setup is everything the operator copies into the server's environment and 1Password.
type Setup struct {
	PasswordHash  string // ADMIN_PASSWORD_HASH
	TOTPSecret    string // ADMIN_TOTP_SECRET, base32
	OTPAuthURI    string // otpauth://totp/... for the QR code
	SessionSecret string // SESSION_SECRET, base64
}

// Generate turns a password into the admin secrets, reading randomness only from random.
func Generate(password string, random io.Reader, labels Labels) (Setup, error) {
	return Setup{}, errors.New(todo)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	return errors.New(todo)
}
