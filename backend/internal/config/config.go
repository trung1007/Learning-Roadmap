package config

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppHost        string
	AppPort        int
	WebOrigin      string
	SupabaseURL    string
	SupabaseSecret string
	CurriculumPath string
	AIEnabled      bool
	AIBaseURL      string
	AIAPIKey       string
	AIModel        string
	AIDailyLimit   int
	AIMaxTokens    int
	AITimeout      time.Duration
}

func Load() (Config, error) {
	loadDotEnv("../.env")
	loadDotEnv(".env")

	c := Config{
		AppHost:        env("APP_HOST", "127.0.0.1"),
		WebOrigin:      env("WEB_ORIGIN", "http://127.0.0.1:3000"),
		SupabaseURL:    strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"),
		SupabaseSecret: strings.TrimSpace(os.Getenv("SUPABASE_SECRET_KEY")),
		CurriculumPath: env("CURRICULUM_PATH", "../curriculum"),
		AIBaseURL:      strings.TrimSpace(os.Getenv("AI_BASE_URL")),
		AIAPIKey:       strings.TrimSpace(os.Getenv("AI_API_KEY")),
		AIModel:        strings.TrimSpace(os.Getenv("AI_MODEL")),
	}
	var err error
	if c.AppPort, err = intEnv("APP_PORT", 8080); err != nil { return Config{}, err }
	if c.AIDailyLimit, err = intEnv("AI_DAILY_REQUEST_LIMIT", 50); err != nil { return Config{}, err }
	if c.AIMaxTokens, err = intEnv("AI_MAX_OUTPUT_TOKENS", 1500); err != nil { return Config{}, err }
	seconds, err := intEnv("AI_TIMEOUT_SECONDS", 90)
	if err != nil { return Config{}, err }
	c.AITimeout = time.Duration(seconds) * time.Second
	c.AIEnabled, err = boolEnv("AI_ENABLED", false)
	if err != nil { return Config{}, err }
	if err := c.Validate(); err != nil { return Config{}, err }
	return c, nil
}

func (c Config) Validate() error {
	if ip := net.ParseIP(c.AppHost); ip == nil || !ip.IsLoopback() || c.AppHost != "127.0.0.1" {
		return errors.New("APP_HOST must be 127.0.0.1")
	}
	if c.AppPort < 1 || c.AppPort > 65535 { return errors.New("APP_PORT must be between 1 and 65535") }
	u, err := url.Parse(c.WebOrigin)
	if err != nil || u.Scheme != "http" || u.Host != "127.0.0.1:3000" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("WEB_ORIGIN must be http://127.0.0.1:3000")
	}
	if c.SupabaseURL != "" {
		u, err := url.Parse(c.SupabaseURL)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return errors.New("SUPABASE_URL must be a valid HTTPS project URL")
		}
	}
	if (c.SupabaseURL == "") != (c.SupabaseSecret == "") { return errors.New("SUPABASE_URL and SUPABASE_SECRET_KEY must be configured together") }
	if c.AIEnabled && (c.AIBaseURL == "" || c.AIModel == "") { return errors.New("AI_ENABLED requires AI_BASE_URL and AI_MODEL") }
	if c.AIEnabled && c.AIAPIKey == "" {
		u, err := url.Parse(c.AIBaseURL)
		if err != nil || u.Scheme != "http" || (u.Hostname() != "127.0.0.1" && u.Hostname() != "localhost") { return errors.New("remote AI providers require AI_API_KEY; keyless providers must use localhost") }
	}
	if c.AIDailyLimit < 1 || c.AIMaxTokens < 1 || c.AITimeout < time.Second { return errors.New("AI request limits and timeout must be positive") }
	if strings.TrimSpace(c.CurriculumPath) == "" { return errors.New("CURRICULUM_PATH must not be empty") }
	return nil
}

func (c Config) Address() string { return net.JoinHostPort(c.AppHost, strconv.Itoa(c.AppPort)) }

func loadDotEnv(path string) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil { return }
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) == "" { continue }
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) { value = value[1:len(value)-1] }
		if _, exists := os.LookupEnv(key); !exists { _ = os.Setenv(key, value) }
	}
}

func env(key, fallback string) string { if v, ok := os.LookupEnv(key); ok { return v }; return fallback }
func intEnv(key string, fallback int) (int, error) {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" { return fallback, nil }
	n, err := strconv.Atoi(v)
	if err != nil { return 0, fmt.Errorf("%s must be an integer", key) }
	return n, nil
}
func boolEnv(key string, fallback bool) (bool, error) {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" { return fallback, nil }
	b, err := strconv.ParseBool(v)
	if err != nil { return false, fmt.Errorf("%s must be true or false", key) }
	return b, nil
}
