package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Profile            string
	Port               int
	DatabaseURL        string
	CORSAllowedOrigins []string
	AutoMigrate        bool
}

func Load() (Config, error) {
	return LoadFrom(".", os.LookupEnv)
}

// LoadFrom keeps environment resolution testable without mutating process state.
// Process variables take precedence over the selected profile, which takes precedence over .env.
func LoadFrom(dir string, lookup func(string) (string, bool)) (Config, error) {
	base, err := readEnv(filepath.Join(dir, ".env"))
	if err != nil {
		return Config{}, fmt.Errorf("read base .env: %w", err)
	}
	profile := strings.TrimSpace(base["APP_PROFILE"])
	if value, ok := lookup("APP_PROFILE"); ok && strings.TrimSpace(value) != "" {
		profile = strings.TrimSpace(value)
	}
	if profile != "develop" && profile != "homol" && profile != "prod" {
		return Config{}, fmt.Errorf("unsupported APP_PROFILE %q (expected develop, homol or prod)", profile)
	}
	profileValues, err := readEnv(filepath.Join(dir, ".env."+profile))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("read profile file .env.%s: %w", profile, err)
		}
		profileValues = map[string]string{}
	}

	get := func(key string) string {
		if value, ok := lookup(key); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
		if value := strings.TrimSpace(profileValues[key]); value != "" {
			return value
		}
		return strings.TrimSpace(base[key])
	}

	port := 7070
	rawPort := get("APP_PORT")
	portVariable := "APP_PORT"
	if railwayPort, ok := lookup("PORT"); ok && strings.TrimSpace(railwayPort) != "" {
		rawPort = strings.TrimSpace(railwayPort)
		portVariable = "PORT"
	}
	if rawPort != "" {
		port, err = strconv.Atoi(rawPort)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("%s must be an integer between 1 and 65535", portVariable)
		}
	}
	databaseURL := get("DATABASE_URL")
	parsedURL, parseErr := url.Parse(databaseURL)
	if databaseURL == "" || parseErr != nil || (parsedURL.Scheme != "postgres" && parsedURL.Scheme != "postgresql") || parsedURL.Host == "" {
		return Config{}, errors.New("DATABASE_URL must be a valid PostgreSQL URL")
	}

	origins := splitCSV(get("CORS_ALLOWED_ORIGINS"))
	for _, origin := range origins {
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.Path != "" || origin == "*" {
			return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS contains invalid origin %q", origin)
		}
	}
	autoMigrate := false
	if raw := get("AUTO_MIGRATE"); raw != "" {
		autoMigrate, err = strconv.ParseBool(raw)
		if err != nil {
			return Config{}, errors.New("AUTO_MIGRATE must be true or false")
		}
	}

	return Config{Profile: profile, Port: port, DatabaseURL: databaseURL, CORSAllowedOrigins: origins, AutoMigrate: autoMigrate}, nil
}

func readEnv(path string) (map[string]string, error) {
	values, err := godotenv.Read(path)
	if err != nil {
		return nil, err
	}
	return values, nil
}

func splitCSV(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if origin := strings.TrimSpace(part); origin != "" {
			result = append(result, origin)
		}
	}
	return result
}
