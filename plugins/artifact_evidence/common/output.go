package common

import (
	"fmt"
	"os"
	"strings"
)

// WriteOutputEnv 写入 /tmp/output.env 供 Job 校验。
func WriteOutputEnv(kv map[string]string) error {
	path := env("OUTPUT_ENV_FILE", "/tmp/output.env")
	var b strings.Builder
	for k, v := range kv {
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("[artifact_evidence] wrote %s\n", path)
	return nil
}
