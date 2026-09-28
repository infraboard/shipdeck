package common

import (
	"fmt"
	"os"
	"strings"
)

func Env(key, def string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		v = strings.TrimSpace(os.Getenv(strings.ToUpper(key)))
	}
	if v == "" {
		v = strings.TrimSpace(os.Getenv(strings.ToLower(key)))
	}
	if v == "" {
		return def
	}
	return v
}

func EnvBool(key string, def bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return def
	}
}

func EnvInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(v, "%d", &n); err != nil {
		return def
	}
	return n
}

// WriteOutputEnv 写入 /tmp/output.env（或 OUTPUT_ENV_FILE）供 Job 校验。
func WriteOutputEnv(kv map[string]string) error {
	path := Env("OUTPUT_ENV_FILE", "/tmp/output.env")
	var b strings.Builder
	for k, v := range kv {
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(sanitizeEnvValue(v))
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("[git] wrote %s\n", path)
	return nil
}

func sanitizeEnvValue(v string) string {
	return strings.ReplaceAll(strings.ReplaceAll(v, "\n", " "), "\r", "")
}

func Fatal(err error) {
	fmt.Fprintf(os.Stderr, "[error] %v\n", err)
	os.Exit(1)
}
