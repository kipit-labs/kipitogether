// Package config reads kipitrip's settings from KIPITRIP_* environment variables.
package config

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	// Addr is the HTTP listen address.
	Addr string
	// DataDir holds the SQLite database. Must be on a local disk (never NFS/SMB).
	DataDir string
	// LogLevel is one of debug, info, warn, error.
	LogLevel string
	// OIDC* is kipitid, and the app's client there.
	OIDCIssuer, OIDCClientID, OIDCClientSecret string
}

func Load() (Config, error) {
	env := func(key, fallback string) string { return cmp.Or(os.Getenv("KIPITRIP_"+key), fallback) }
	c := Config{
		Addr:             env("ADDR", ":8080"),
		DataDir:          env("DATA_DIR", "/data"),
		LogLevel:         env("LOG_LEVEL", "info"),
		OIDCIssuer:       strings.TrimRight(env("OIDC_ISSUER", ""), "/"),
		OIDCClientID:     env("OIDC_CLIENT_ID", ""),
		OIDCClientSecret: env("OIDC_CLIENT_SECRET", ""),
	}
	if c.OIDCIssuer == "" || c.OIDCClientID == "" || c.OIDCClientSecret == "" {
		return c, errors.New("kipitrip runs with kipitid: set KIPITRIP_OIDC_ISSUER, KIPITRIP_OIDC_CLIENT_ID and KIPITRIP_OIDC_CLIENT_SECRET")
	}
	return c, nil
}

func (c Config) DBPath() string { return filepath.Join(c.DataDir, "kipitrip.db") }
