package config

import (
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kipit-labs/kipitid/accounts"
)

func TestPrefixes(t *testing.T) {
	got := prefixes("10.42.0.0/16, 127.0.0.1,junk, ::1")
	want := []netip.Prefix{
		netip.MustParsePrefix("10.42.0.0/16"),
		netip.MustParsePrefix("127.0.0.1/32"),
		netip.MustParsePrefix("::1/128"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("prefixes = %v, want %v", got, want)
	}
}

func TestLoad(t *testing.T) {
	t.Setenv("KIPITRIP_ADDR", ":9090")
	c, err := Load()
	if err != nil || c.AppURL != "http://localhost:9090" {
		t.Errorf("AppURL = %q (%v), want the listen port on localhost", c.AppURL, err)
	}
	t.Setenv("KIPITRIP_REAL_IP_HEADER", "CF-Connecting-IP")
	if _, err := Load(); err == nil {
		t.Error("a real IP header without trusted proxies was accepted")
	}
}

// Secure cookies follow the app URL's scheme unless set.
func TestCookieSecure(t *testing.T) {
	for _, tc := range []struct {
		appURL, set string
		want        bool
	}{
		{"", "", false},
		{"http://chat.example.com", "", false},
		{"https://chat.example.com", "", true},
		{"https://chat.example.com", "false", false},
		{"http://chat.example.com", "true", true},
	} {
		t.Setenv("KIPITRIP_APP_URL", tc.appURL)
		t.Setenv("KIPITRIP_COOKIE_SECURE", tc.set)
		if c, err := Load(); err != nil || c.CookieSecure != tc.want {
			t.Errorf("%q with %q: %v, %v", tc.appURL, tc.set, c.CookieSecure, err)
		}
	}
}

func TestSMTPPort(t *testing.T) {
	if c, err := Load(); err != nil || c.SMTPPort != 587 || c.SMTPSecurity != "starttls" {
		t.Errorf("defaults: %d %q %v", c.SMTPPort, c.SMTPSecurity, err)
	}
	t.Setenv("KIPITRIP_SMTP_PORT", "four")
	if _, err := Load(); err == nil {
		t.Error("a port that isn't a number")
	}
}

// The provider's three settings go together, and only a provider lets local sign-in go.
func TestOIDC(t *testing.T) {
	if c, err := Load(); err != nil || c.OIDCIssuer != "" || c.LocalLoginOff {
		t.Errorf("defaults: %+v %v", c, err)
	}
	t.Setenv("KIPITRIP_LOCAL_LOGIN", "false")
	if _, err := Load(); err == nil {
		t.Error("local login off with no provider")
	}
	t.Setenv("KIPITRIP_OIDC_ISSUER", "https://id.example.com/")
	if _, err := Load(); err == nil {
		t.Error("an issuer with no client")
	}
	t.Setenv("KIPITRIP_OIDC_CLIENT_ID", "kipitrip")
	t.Setenv("KIPITRIP_OIDC_CLIENT_SECRET", "secret")
	if c, err := Load(); err != nil || c.OIDCIssuer != "https://id.example.com" || !c.LocalLoginOff {
		t.Errorf("connected: %+v %v", c, err)
	}
}

// Admins need a second factor unless the setting says exactly false: a typo keeps it on.
func TestAdminMFA(t *testing.T) {
	for v, optional := range map[string]bool{"": false, "true": false, "no": false, "False": false, "false": true} {
		t.Setenv("KIPITRIP_ADMIN_MFA", v)
		if c, err := Load(); err != nil || c.AdminMFAOptional != optional {
			t.Errorf("%q: optional %v, %v", v, c.AdminMFAOptional, err)
		}
	}
}

func TestAuditRetention(t *testing.T) {
	for v, keep := range map[string]time.Duration{"": accounts.DefaultAuditRetention, "30": 30 * 24 * time.Hour, "0": accounts.KeepAudit} {
		t.Setenv("KIPITRIP_AUDIT_RETENTION_DAYS", v)
		if c, err := Load(); err != nil || c.AuditRetention != keep {
			t.Errorf("%q: %v, %v", v, c.AuditRetention, err)
		}
	}
	for _, v := range []string{"-1", "a year", "1y", "99999999"} {
		t.Setenv("KIPITRIP_AUDIT_RETENTION_DAYS", v)
		if _, err := Load(); err == nil {
			t.Errorf("%q was taken", v)
		}
	}
}

// An install from when the app was kipitogether starts as it was: its settings count, under the new ones, and its
// database is used where it is until there is a new one.
func TestFromKipitogether(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("KIPITOGETHER_DATA_DIR", dir)
	t.Setenv("KIPITOGETHER_LOG_LEVEL", "warn")
	t.Setenv("KIPITRIP_LOG_LEVEL", "error")
	c, err := Load()
	if err != nil || c.DataDir != dir || c.LogLevel != "error" {
		t.Fatalf("data in %q, level %q (%v)", c.DataDir, c.LogLevel, err)
	}
	for _, name := range []string{"kipitrip.db", "kipitogether.db", "kipitrip.db"} { // none, the old one, both
		if got := c.DBPath(); got != filepath.Join(dir, name) {
			t.Errorf("DBPath = %q, want %s", got, name)
		}
		next := map[string]string{"kipitrip.db": "kipitogether.db", "kipitogether.db": "kipitrip.db"}[name]
		if err := os.WriteFile(filepath.Join(dir, next), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
