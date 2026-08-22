package config

import (
	"strings"
	"testing"
)

func TestReadEnvironmentReportsAllInvalidSettings(t *testing.T) {
	values := map[string]string{
		"STORAGE_MODE":     "postgres",
		"REQUEST_TIMEOUT":  "20s",
		"SHUTDOWN_TIMEOUT": "5s",
		"MAX_UPLOAD_BYTES": "none",
		"ALLOWED_ORIGINS":  ", ,",
	}
	_, err := ReadEnvironment(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	if err == nil {
		t.Fatal("expected invalid configuration")
	}
	for _, field := range []string{"DATABASE_URL", "REQUEST_TIMEOUT", "MAX_UPLOAD_BYTES", "ALLOWED_ORIGINS"} {
		if !strings.Contains(err.Error(), field) {
			t.Fatalf("error does not mention %s: %v", field, err)
		}
	}
}

func TestReadEnvironmentNormalizesOrigins(t *testing.T) {
	values := map[string]string{
		"ALLOWED_ORIGINS": "https://lab.example, https://lab.example,https://archive.example",
	}
	settings, err := ReadEnvironment(func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.AllowedOrigins) != 2 {
		t.Fatalf("expected two unique origins, got %#v", settings.AllowedOrigins)
	}
}
