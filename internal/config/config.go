package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddress     string
	DatabaseURL     string
	StorageMode     string
	AttachmentRoot  string
	RequestTimeout  time.Duration
	ShutdownTimeout time.Duration
	MaxUploadBytes  int64
	AllowedOrigins  []string
	LogLevel        string
}

type Lookup func(string) (string, bool)

type decoder struct {
	lookup   Lookup
	problems []string
}

func Load() (Config, error) {
	return ReadEnvironment(os.LookupEnv)
}

func ReadEnvironment(lookup Lookup) (Config, error) {
	read := decoder{lookup: lookup}
	settings := Config{
		HTTPAddress:     read.text("HTTP_ADDRESS", ":8080"),
		DatabaseURL:     read.text("DATABASE_URL", ""),
		StorageMode:     strings.ToLower(read.text("STORAGE_MODE", "memory")),
		AttachmentRoot:  read.text("ATTACHMENT_ROOT", "./var/attachments"),
		RequestTimeout:  read.duration("REQUEST_TIMEOUT", 8*time.Second),
		ShutdownTimeout: read.duration("SHUTDOWN_TIMEOUT", 12*time.Second),
		MaxUploadBytes:  read.positiveInteger("MAX_UPLOAD_BYTES", 16<<20),
		AllowedOrigins:  read.list("ALLOWED_ORIGINS", []string{"http://localhost:5173"}),
		LogLevel:        strings.ToLower(read.text("LOG_LEVEL", "info")),
	}

	switch settings.StorageMode {
	case "memory":
	case "postgres":
		if settings.DatabaseURL == "" {
			read.reject("DATABASE_URL", "is required when STORAGE_MODE is postgres")
		}
	default:
		read.reject("STORAGE_MODE", "must be memory or postgres")
	}

	if settings.RequestTimeout >= settings.ShutdownTimeout {
		read.reject("REQUEST_TIMEOUT", "must be shorter than SHUTDOWN_TIMEOUT")
	}
	if len(settings.AllowedOrigins) == 0 {
		read.reject("ALLOWED_ORIGINS", "must contain at least one origin")
	}

	if len(read.problems) != 0 {
		return Config{}, fmt.Errorf("invalid configuration: %s", strings.Join(read.problems, "; "))
	}
	return settings, nil
}

func (d *decoder) text(key, fallback string) string {
	value, present := d.lookup(key)
	if !present || strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

func (d *decoder) duration(key string, fallback time.Duration) time.Duration {
	value, present := d.lookup(key)
	if !present || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		d.reject(key, "must be a positive Go duration")
		return fallback
	}
	return parsed
}

func (d *decoder) positiveInteger(key string, fallback int64) int64 {
	value, present := d.lookup(key)
	if !present || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || parsed <= 0 {
		d.reject(key, "must be a positive integer")
		return fallback
	}
	return parsed
}

func (d *decoder) list(key string, fallback []string) []string {
	value, present := d.lookup(key)
	if !present || strings.TrimSpace(value) == "" {
		return append([]string(nil), fallback...)
	}

	seen := make(map[string]struct{})
	values := make([]string, 0)
	for _, candidate := range strings.Split(value, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		if _, duplicate := seen[candidate]; duplicate {
			continue
		}
		seen[candidate] = struct{}{}
		values = append(values, candidate)
	}
	return values
}

func (d *decoder) reject(key, reason string) {
	d.problems = append(d.problems, key+" "+reason)
}
