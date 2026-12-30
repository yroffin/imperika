// Package settings reads the configuration from environment variables (ADR 0003).
package settings

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"slices"
	"strings"
)

// DemoEmail is the only account of the demo, an admin.
const DemoEmail = "demo@example.com"

// Settings is the configuration of the game.
type Settings struct {
	// PlayerEmails and AdminEmails tell who may sign in. An admin may also play.
	PlayerEmails, AdminEmails []string
	// OIDCIssuer is the OpenID provider (Cloudflare Access), found by its discovery document.
	OIDCIssuer       string
	OIDCClientID     string
	OIDCClientSecret string
	// Demo opens a password login and is refused together with OIDC.
	Demo bool
	// TechnologiesFile is the file of the technologies to read, empty for the one of the binary (ADR 0036).
	TechnologiesFile string
	// SystemsFile is the same for the systems (ADR 0038).
	SystemsFile string
}

const placeholder = "CHANGE_ME"

// Load reads the settings with getenv (os.Getenv in production).
func Load(getenv func(string) string) (Settings, error) {
	get := func(name string) string {
		if v := strings.TrimSpace(getenv(name)); v != placeholder {
			return v
		}
		return ""
	}
	s := Settings{OIDCIssuer: get("OIDC_ISSUER"), OIDCClientID: get("OIDC_CLIENT_ID"), OIDCClientSecret: get("OIDC_CLIENT_SECRET"),
		Demo: get("DEMO") == "1", TechnologiesFile: get("TECHNOLOGIES_FILE"), SystemsFile: get("SYSTEMS_FILE")}
	if s.Demo {
		if s.OIDCClientID != "" {
			return s, errors.New("DEMO=1 opens a password login: unset it, or unset OIDC_CLIENT_ID")
		}
		s.AdminEmails = []string{DemoEmail}
		return s, nil
	}
	var err error
	if s.PlayerEmails, err = addresses("PLAYER_EMAILS", get("PLAYER_EMAILS")); err != nil {
		return s, err
	}
	if s.AdminEmails, err = addresses("ADMIN_EMAILS", get("ADMIN_EMAILS")); err != nil {
		return s, err
	}
	if len(s.AdminEmails) == 0 {
		return s, errors.New("ADMIN_EMAILS is missing: nobody could observe the world")
	}
	if s.OIDCIssuer == "" {
		return s, errors.New("OIDC_ISSUER is missing")
	}
	if issuer, err := url.Parse(s.OIDCIssuer); err != nil || issuer.Scheme != "https" || issuer.Host == "" {
		return s, fmt.Errorf("OIDC_ISSUER: %q is not an https URL", s.OIDCIssuer)
	}
	if s.OIDCClientID == "" {
		return s, errors.New("OIDC_CLIENT_ID is missing")
	}
	if s.OIDCClientSecret == "" {
		return s, errors.New("OIDC_CLIENT_SECRET is missing")
	}
	return s, nil
}

func addresses(name, list string) ([]string, error) {
	var out []string
	for _, raw := range strings.Split(list, ",") {
		if raw = strings.TrimSpace(raw); raw == "" {
			continue
		}
		address, err := mail.ParseAddress(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %q is not an email address", name, raw)
		}
		out = append(out, strings.ToLower(address.Address))
	}
	return out, nil
}

// IsAdmin tells whether this email may observe and intervene.
func (s Settings) IsAdmin(email string) bool {
	return email != "" && slices.Contains(s.AdminEmails, strings.ToLower(email))
}

// Allows tells whether this email may sign in.
func (s Settings) Allows(email string) bool {
	return s.IsAdmin(email) || email != "" && slices.Contains(s.PlayerEmails, strings.ToLower(email))
}
