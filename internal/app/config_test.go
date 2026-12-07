package app_test

import (
	"errors"
	"strings"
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

func TestValidateProductionNeedsSecretsAndHTTPS(t *testing.T) {
	ok := map[string]string{
		"PUBLIC_URL": "https://f.test", "RESEND_API_KEY": "k",
		"TURNSTILE_SITE_KEY": "ts", "TURNSTILE_SECRET_KEY": "tk",
	}
	if err := app.LoadConfig(env(ok)).Validate(); err != nil {
		t.Fatalf("complete production config rejected: %v", err)
	}
	for _, drop := range []string{"PUBLIC_URL", "RESEND_API_KEY", "TURNSTILE_SITE_KEY", "TURNSTILE_SECRET_KEY"} {
		m := map[string]string{}
		for k, v := range ok {
			if k != drop {
				m[k] = v
			}
		}
		if err := app.LoadConfig(env(m)).Validate(); err == nil {
			t.Errorf("production config without %s accepted", drop)
		}
	}
	http := map[string]string{}
	for k, v := range ok {
		http[k] = v
	}
	http["PUBLIC_URL"] = "http://f.test"
	if err := app.LoadConfig(env(http)).Validate(); err == nil {
		t.Error("production PUBLIC_URL over http accepted")
	}
	half := map[string]string{"GOOGLE_CLIENT_ID": "g"}
	for k, v := range ok {
		half[k] = v
	}
	if err := app.LoadConfig(env(half)).Validate(); err == nil {
		t.Error("Google client id without secret accepted")
	}
}

func TestDevNeedsNoSecrets(t *testing.T) {
	c := app.LoadConfig(env(map[string]string{"DEV": "1"}))
	if err := c.Validate(); err != nil {
		t.Fatalf("dev config rejected: %v", err)
	}
	if c.PublicURL != "http://localhost:4321" {
		t.Errorf("dev PUBLIC_URL = %q", c.PublicURL)
	}
	if c.TurnstileSiteKey != "1x00000000000000000000AA" || c.TurnstileSecretKey != "1x0000000000000000000000000000000AA" {
		t.Errorf("dev Turnstile keys are not Cloudflare's test keys: %q %q", c.TurnstileSiteKey, c.TurnstileSecretKey)
	}
	if c.SecureCookies() {
		t.Error("dev over http uses Secure cookies")
	}
	if !app.LoadConfig(env(map[string]string{"PUBLIC_URL": "https://f.test"})).SecureCookies() {
		t.Error("production cookies are not Secure")
	}
}

func TestAdminListenerNeedsATokenEvenInDev(t *testing.T) {
	for _, dev := range []string{"", "1"} {
		c := app.LoadConfig(env(map[string]string{"DEV": dev, "ADMIN_ADDR": "127.0.0.1:9090"}))
		if c.AdminAddr != "127.0.0.1:9090" {
			t.Fatalf("AdminAddr = %q", c.AdminAddr)
		}
		err := c.Validate()
		if !errors.Is(err, app.ErrMetricsToken) {
			t.Errorf("DEV=%q: ADMIN_ADDR without token: err = %v", dev, err)
		}
	}
	c := app.LoadConfig(env(map[string]string{"DEV": "1", "ADMIN_ADDR": ":9090", "METRICS_TOKEN": strings.Repeat("t", 32)}))
	if err := c.Validate(); err != nil || c.MetricsToken != strings.Repeat("t", 32) {
		t.Errorf("with a token: err = %v, token %q", err, c.MetricsToken)
	}
	if c := app.LoadConfig(env(map[string]string{"DEV": "1"})); c.AdminAddr != "" || c.Validate() != nil {
		t.Errorf("no admin listener by default: %+v", c)
	}
}

func TestAdminListenerRefusesAShortToken(t *testing.T) {
	c := app.LoadConfig(env(map[string]string{"DEV": "1", "ADMIN_ADDR": ":9090", "METRICS_TOKEN": strings.Repeat("t", 31)}))
	err := c.Validate()
	if !errors.Is(err, app.ErrMetricsTokenShort) || errors.Is(err, app.ErrMetricsToken) {
		t.Errorf("31-char token: err = %v", err)
	}
}

func TestMailFromDefault(t *testing.T) {
	if got := app.LoadConfig(env(nil)).MailFrom; got != "Familista <hola@alvarofernandez.dev>" {
		t.Errorf("MailFrom = %q", got)
	}
}

func TestLoadConfigPruebasIsOffByDefaultAndParsesBooleans(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "false": false, "nope": false, "1": true, "true": true} {
		if got := app.LoadConfig(env(map[string]string{"PRUEBAS": v})).Pruebas; got != want {
			t.Errorf("PRUEBAS=%q -> %v, want %v", v, got, want)
		}
	}
	if app.LoadConfig(env(nil)).Pruebas {
		t.Error("Pruebas is on by default")
	}
}

func TestLoadConfigProximamenteIsOffByDefaultAndParsesBooleans(t *testing.T) {
	for v, want := range map[string]bool{"": false, "0": false, "false": false, "nope": false, "1": true, "true": true} {
		if got := app.LoadConfig(env(map[string]string{"PROXIMAMENTE": v})).Proximamente; got != want {
			t.Errorf("PROXIMAMENTE=%q -> %v, want %v", v, got, want)
		}
	}
	if app.LoadConfig(env(nil)).Proximamente {
		t.Error("Proximamente is on by default")
	}
}
