package app_test

import (
	"testing"

	"github.com/alvaroofernaandez/familista/internal/app"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestLoadConfigDefaults(t *testing.T) {
	c := app.LoadConfig(env(nil))
	if c.Addr != ":8080" || c.DatabasePath != "./data/familista.sqlite" || c.Dev {
		t.Fatalf("defaults wrong: %+v", c)
	}
}

func TestLoadConfigOverrides(t *testing.T) {
	c := app.LoadConfig(env(map[string]string{
		"ADDR": "127.0.0.1:9", "DATABASE_PATH": "/x.db", "DEV": "1", "PUBLIC_URL": "https://f.test",
		"RESEND_API_KEY": "k", "MAIL_FROM": "a@b", "GOOGLE_CLIENT_ID": "g", "GOOGLE_CLIENT_SECRET": "s",
		"TURNSTILE_SITE_KEY": "ts", "TURNSTILE_SECRET_KEY": "tk",
	}))
	if c.Addr != "127.0.0.1:9" || c.DatabasePath != "/x.db" || !c.Dev || c.PublicURL != "https://f.test" ||
		c.ResendAPIKey != "k" || c.MailFrom != "a@b" || c.GoogleClientID != "g" || c.GoogleClientSecret != "s" ||
		c.TurnstileSiteKey != "ts" || c.TurnstileSecretKey != "tk" {
		t.Fatalf("overrides wrong: %+v", c)
	}
}

func TestLoadConfigDevAcceptsTruthyValues(t *testing.T) {
	for v, want := range map[string]bool{"1": true, "true": true, "0": false, "false": false, "": false} {
		if got := app.LoadConfig(env(map[string]string{"DEV": v})).Dev; got != want {
			t.Errorf("DEV=%q -> %v, want %v", v, got, want)
		}
	}
}
