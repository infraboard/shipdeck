package common

import (
	"fmt"
	"os"
	"strings"
)

// WriteOutputEnv 写入 Job 输出文件。
func WriteOutputEnv(kv map[string]string) error {
	path := env("DOCKER_RUNNER_OUTPUT_MOUNT_PATH", "")
	if path == "" {
		path = env("OUTPUT_ENV_FILE", "/tmp/output.env")
	}
	var b strings.Builder
	for k, v := range kv {
		v = strings.ReplaceAll(v, "\n", " ")
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(v)
		b.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		return err
	}
	fmt.Printf("[mdeploy] wrote output.env path=%s keys=%d\n", path, len(kv))
	return nil
}
