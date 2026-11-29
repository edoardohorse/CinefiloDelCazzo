// Package config loads runtime settings from the environment.
package config

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL string
	Port        string
	// TrustedProxies lists the networks allowed to set Remote-* auth headers.
	TrustedProxies []netip.Prefix
	// DevUser, when set, authenticates every request as this user (local dev only).
	DevUser string
	// TMDBToken is the TMDB v4 read access token used for title autocomplete (optional).
	TMDBToken string
	// BasePath is the public prefix the gateway serves the app under ("" or "/cinefilodelcazzo").
	BasePath string
	// VAPID keys and subject (mailto: or https:) for Web Push (CDC-14); notifications are off without them.
	VAPIDPublicKey, VAPIDPrivateKey, VAPIDSubject string
}

func Load() (Config, error) {
	c := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        getenv("PORT", "8080"),
		DevUser:     os.Getenv("DEV_USER"),
		TMDBToken:   os.Getenv("TMDB_API_TOKEN"),
		BasePath:    strings.TrimRight(os.Getenv("PUBLIC_BASE_PATH"), "/"),

		VAPIDPublicKey:  os.Getenv("VAPID_PUBLIC_KEY"),
		VAPIDPrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
		VAPIDSubject:    getenv("VAPID_SUBJECT", "mailto:admin@localhost"),
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	for _, s := range strings.Split(getenv("TRUSTED_PROXY", "127.0.0.1/32,::1/128"), ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return c, fmt.Errorf("invalid TRUSTED_PROXY %q: %w", s, err)
		}
		c.TrustedProxies = append(c.TrustedProxies, p)
	}
	return c, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
