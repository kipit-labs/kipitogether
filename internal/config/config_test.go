package config

import "testing"

func TestLoad(t *testing.T) {
	if _, err := Load(); err == nil {
		t.Error("ran without kipitid")
	}
	t.Setenv("KIPITRIP_OIDC_ISSUER", "https://id.example.com/")
	t.Setenv("KIPITRIP_OIDC_CLIENT_ID", "trip")
	t.Setenv("KIPITRIP_OIDC_CLIENT_SECRET", "secret")
	if c, err := Load(); err != nil || c.OIDCIssuer != "https://id.example.com" || c.Addr != ":8080" || c.DBPath() != "/data/kipitrip.db" {
		t.Errorf("%+v, %v", c, err)
	}
}
