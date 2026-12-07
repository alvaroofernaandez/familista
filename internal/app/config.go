package app

import (
	"errors"
	"strconv"
	"strings"
)

// Config is the process configuration, read from the environment.
type Config struct {
	Addr         string
	PublicURL    string
	DatabasePath string
	Dev          bool

	ResendAPIKey string
	MailFrom     string

	GoogleClientID     string
	GoogleClientSecret string

	TurnstileSiteKey   string
	TurnstileSecretKey string

	// AdminAddr is the listener of the read-only admin API (/api/admin/*), meant
	// for loopback only; empty means no admin listener. It needs MetricsToken.
	AdminAddr    string
	MetricsToken string

	// Pruebas turns on the test accounts and test members of preprod
	// (PRUEBAS=true). Off by default; production never sets it.
	Pruebas bool

	// Proximamente locks the site behind a coming-soon page (PROXIMAMENTE=true):
	// no API, no sign-in. Off by default; launching means removing it.
	Proximamente bool
}

// ErrMetricsToken is returned by Validate when ADMIN_ADDR has no METRICS_TOKEN.
var ErrMetricsToken = errors.New("METRICS_TOKEN is required with ADMIN_ADDR")

// ErrMetricsTokenShort is returned by Validate when the token is too short to resist guessing.
var ErrMetricsTokenShort = errors.New("METRICS_TOKEN must be at least 32 characters")

const minMetricsToken = 32

// Cloudflare's documented always-pass Turnstile test keys (development only).
const (
	turnstileTestSiteKey = "1x00000000000000000000AA"
	turnstileTestSecret  = "1x0000000000000000000000000000000AA"
)

// LoadConfig reads the configuration through getenv (os.Getenv in production).
// In development, missing values get local defaults so no secret is needed.
func LoadConfig(getenv func(string) string) Config {
	dev, _ := strconv.ParseBool(getenv("DEV"))
	pruebas, _ := strconv.ParseBool(getenv("PRUEBAS"))
	proximamente, _ := strconv.ParseBool(getenv("PROXIMAMENTE"))
	c := Config{
		Addr:               or(getenv("ADDR"), ":8080"),
		PublicURL:          strings.TrimRight(getenv("PUBLIC_URL"), "/"),
		DatabasePath:       or(getenv("DATABASE_PATH"), "./data/familista.sqlite"),
		Dev:                dev,
		ResendAPIKey:       getenv("RESEND_API_KEY"),
		MailFrom:           or(getenv("MAIL_FROM"), "Familista <hola@alvarofernandez.dev>"),
		GoogleClientID:     getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: getenv("GOOGLE_CLIENT_SECRET"),
		TurnstileSiteKey:   getenv("TURNSTILE_SITE_KEY"),
		TurnstileSecretKey: getenv("TURNSTILE_SECRET_KEY"),
		AdminAddr:          getenv("ADMIN_ADDR"),
		MetricsToken:       getenv("METRICS_TOKEN"),
		Pruebas:            pruebas,
		Proximamente:       proximamente,
	}
	if dev {
		c.PublicURL = or(c.PublicURL, "http://localhost:4321")
		if c.TurnstileSiteKey == "" && c.TurnstileSecretKey == "" {
			c.TurnstileSiteKey, c.TurnstileSecretKey = turnstileTestSiteKey, turnstileTestSecret
		}
	}
	return c
}

// Validate refuses a production configuration that could not sign anyone in
// safely: it needs an https PUBLIC_URL, Resend and Turnstile. Development
// needs nothing.
func (c Config) Validate() error {
	var errs []error
	if c.GoogleClientID != "" && c.GoogleClientSecret == "" {
		errs = append(errs, errors.New("GOOGLE_CLIENT_SECRET is required with GOOGLE_CLIENT_ID"))
	}
	if c.AdminAddr != "" {
		if c.MetricsToken == "" {
			errs = append(errs, ErrMetricsToken)
		} else if len(c.MetricsToken) < minMetricsToken {
			errs = append(errs, ErrMetricsTokenShort)
		}
	}
	if !c.Dev {
		if !strings.HasPrefix(c.PublicURL, "https://") {
			errs = append(errs, errors.New("PUBLIC_URL must be an https URL"))
		}
		if c.ResendAPIKey == "" {
			errs = append(errs, errors.New("RESEND_API_KEY is required"))
		}
		if c.TurnstileSiteKey == "" || c.TurnstileSecretKey == "" {
			errs = append(errs, errors.New("TURNSTILE_SITE_KEY and TURNSTILE_SECRET_KEY are required"))
		}
	}
	return errors.Join(errs...)
}

// SecureCookies is true except in development over plain http.
func (c Config) SecureCookies() bool {
	return !c.Dev || strings.HasPrefix(c.PublicURL, "https://")
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
