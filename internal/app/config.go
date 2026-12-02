package app

import "strconv"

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
}

// LoadConfig reads the configuration through getenv (os.Getenv in production).
func LoadConfig(getenv func(string) string) Config {
	dev, _ := strconv.ParseBool(getenv("DEV"))
	return Config{
		Addr:               or(getenv("ADDR"), ":8080"),
		PublicURL:          getenv("PUBLIC_URL"),
		DatabasePath:       or(getenv("DATABASE_PATH"), "./data/familista.sqlite"),
		Dev:                dev,
		ResendAPIKey:       getenv("RESEND_API_KEY"),
		MailFrom:           getenv("MAIL_FROM"),
		GoogleClientID:     getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: getenv("GOOGLE_CLIENT_SECRET"),
		TurnstileSiteKey:   getenv("TURNSTILE_SITE_KEY"),
		TurnstileSecretKey: getenv("TURNSTILE_SECRET_KEY"),
	}
}

func or(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
