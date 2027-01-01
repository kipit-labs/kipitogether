// Package config reads kipitrip's settings from KIPITRIP_* environment variables.
package config

import (
	"cmp"
	"errors"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/kipit-labs/kipitid/accounts"
)

type Config struct {
	// Addr is the HTTP listen address for the app and API.
	Addr string
	// DataDir holds the SQLite database. Must be on a local disk (never NFS/SMB).
	DataDir string
	// LogLevel is one of debug, info, warn, error.
	LogLevel string
	// SetupToken, if set, replaces the random token printed on first start
	// that is required to create the admin account.
	SetupToken string
	// RegistrationEnabled lets anyone create an account once the admin
	// exists. Off, only the admin's invites let people in.
	RegistrationEnabled bool
	// AppURL is the public URL, used in invite links.
	AppURL string
	// CookieSecure marks the session cookie Secure (__Host-) and turns on HSTS: on by default with an https AppURL.
	CookieSecure bool
	// RealIPHeader is the header a reverse proxy puts the client IP in, e.g.
	// CF-Connecting-IP; read only on requests from TrustedProxies.
	RealIPHeader   string
	TrustedProxies []netip.Prefix
	// SMTP* is the server email goes through (invites, password resets). With no host, the app sends no email.
	SMTPHost, SMTPSecurity, SMTPUsername, SMTPPassword, SMTPFrom string
	SMTPPort                                                     int
	// OIDC* is the OpenID Connect provider (kipitid) people sign in at; with no issuer, they sign in with passwords.
	OIDCIssuer, OIDCClientID, OIDCClientSecret string
	// LocalLoginOff (KIPITRIP_LOCAL_LOGIN=false) stops passwords and passkeys signing in: the provider is the only way in.
	LocalLoginOff bool
	// SecretKey (KIPITRIP_SECRET_KEY) seals the authenticator apps' keys in the database; without it, no one can turn
	// an authenticator app on (passkeys still serve as a second factor).
	SecretKey string
	// AdminMFAOptional lets admins without a second factor act as admins (KIPITRIP_ADMIN_MFA=false).
	AdminMFAOptional bool
	// AuditRetention is how long the audit log is kept (KIPITRIP_AUDIT_RETENTION_DAYS); accounts.KeepAudit for ever.
	AuditRetention time.Duration
	// Version is the running build (set by main, not the environment).
	Version string
}

func Load() (Config, error) {
	addr := env("KIPITRIP_ADDR", ":8080")
	_, port, _ := net.SplitHostPort(addr)
	appURL := strings.TrimRight(env("KIPITRIP_APP_URL", "http://localhost:"+port), "/")
	c := Config{
		Addr:                addr,
		DataDir:             env("KIPITRIP_DATA_DIR", "/data"),
		LogLevel:            env("KIPITRIP_LOG_LEVEL", "info"),
		SetupToken:          env("KIPITRIP_SETUP_TOKEN", ""),
		RegistrationEnabled: env("KIPITRIP_REGISTRATION_ENABLED", "false") == "true",
		AppURL:              appURL,
		CookieSecure:        env("KIPITRIP_COOKIE_SECURE", strconv.FormatBool(strings.HasPrefix(appURL, "https://"))) == "true",
		RealIPHeader:        strings.TrimSpace(env("KIPITRIP_REAL_IP_HEADER", "")),
		TrustedProxies:      prefixes(env("KIPITRIP_TRUSTED_PROXIES", "")),

		SMTPHost:     env("KIPITRIP_SMTP_HOST", ""),
		SMTPSecurity: env("KIPITRIP_SMTP_SECURITY", "starttls"),
		SMTPUsername: env("KIPITRIP_SMTP_USERNAME", ""),
		SMTPPassword: env("KIPITRIP_SMTP_PASSWORD", ""),
		SMTPFrom:     env("KIPITRIP_SMTP_FROM", ""),

		OIDCIssuer:       strings.TrimRight(env("KIPITRIP_OIDC_ISSUER", ""), "/"),
		OIDCClientID:     env("KIPITRIP_OIDC_CLIENT_ID", ""),
		OIDCClientSecret: env("KIPITRIP_OIDC_CLIENT_SECRET", ""),
		LocalLoginOff:    env("KIPITRIP_LOCAL_LOGIN", "true") == "false",
		SecretKey:        env("KIPITRIP_SECRET_KEY", ""),
		AdminMFAOptional: env("KIPITRIP_ADMIN_MFA", "true") == "false",
	}
	var err error
	if c.SMTPPort, err = strconv.Atoi(env("KIPITRIP_SMTP_PORT", "587")); err != nil {
		return c, errors.New("KIPITRIP_SMTP_PORT must be a number")
	}
	days, err := strconv.Atoi(env("KIPITRIP_AUDIT_RETENTION_DAYS", "365"))
	if err != nil || days < 0 || days > 36500 {
		return c, errors.New("KIPITRIP_AUDIT_RETENTION_DAYS must be a number of days, or 0 to keep the audit log for ever")
	}
	if c.AuditRetention = time.Duration(days) * 24 * time.Hour; days == 0 {
		c.AuditRetention = accounts.KeepAudit
	}
	if c.RealIPHeader != "" && len(c.TrustedProxies) == 0 {
		return c, errors.New("KIPITRIP_REAL_IP_HEADER needs KIPITRIP_TRUSTED_PROXIES: the proxies allowed to set it")
	}
	if (c.OIDCIssuer == "") != (c.OIDCClientID == "") || (c.OIDCIssuer == "") != (c.OIDCClientSecret == "") {
		return c, errors.New("KIPITRIP_OIDC_ISSUER, KIPITRIP_OIDC_CLIENT_ID and KIPITRIP_OIDC_CLIENT_SECRET go together")
	}
	if c.LocalLoginOff && c.OIDCIssuer == "" {
		return c, errors.New("KIPITRIP_LOCAL_LOGIN=false needs KIPITRIP_OIDC_ISSUER: no one could sign in")
	}
	return c, nil
}

// DBPath is the database's file. One from when the app was kipitogether is used where it is, never moved, so the older
// image still finds it.
func (c Config) DBPath() string {
	now, before := filepath.Join(c.DataDir, "kipitrip.db"), filepath.Join(c.DataDir, "kipitogether.db")
	if !exists(now) && exists(before) {
		return before
	}
	return now
}

// exists also says so of a file it can't look at: starting on an empty database beside it would hide the people's data.
func exists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// prefixes parses a comma-separated list of CIDRs or addresses, skipping
// invalid entries.
func prefixes(list string) []netip.Prefix {
	var out []netip.Prefix
	for _, f := range strings.Split(list, ",") {
		f = strings.TrimSpace(f)
		if p, err := netip.ParsePrefix(f); err == nil {
			out = append(out, p.Masked())
		} else if a, err := netip.ParseAddr(f); err == nil {
			out = append(out, netip.PrefixFrom(a.Unmap(), a.Unmap().BitLen()))
		}
	}
	return out
}

// env reads a setting, or what it was called when the app was kipitogether: an install from then keeps its settings.
func env(key, fallback string) string {
	return cmp.Or(os.Getenv(key), os.Getenv(strings.Replace(key, "KIPITRIP_", "KIPITOGETHER_", 1)), fallback)
}
