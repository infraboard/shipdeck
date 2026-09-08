package script

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// WorkspaceEnvPathVar is set by InjectEnv to the absolute path of the workspace env file.
	WorkspaceEnvPathVar = "SCRIPT_WORKSPACE_ENV_FILE"

	workspaceEnvFileName = "intput.env"
)

// applyEnvFileVars writes envVars (except SCRIPT_WORKSPACE_ENV_FILE and EnvFileDenyKeys) to workspace intput.env and sets WorkspaceEnvPathVar.
func applyEnvFileVars(in *ExecuteScriptRequest) error {
	if len(in.envVars) == 0 {
		return nil
	}
	deny := in.envFileDenyKeys
	fileVars := make(map[string]string, len(in.envVars))
	for k, v := range in.envVars {
		if strings.EqualFold(k, WorkspaceEnvPathVar) {
			continue
		}
		uk := strings.ToUpper(strings.TrimSpace(k))
		if _, skip := deny[uk]; skip {
			continue
		}
		fileVars[k] = v
	}
	if len(fileVars) == 0 {
		return nil
	}
	path := filepath.Join(in.workDir, workspaceEnvFileName)
	if err := writeKeyValueEnvFile(path, fileVars); err != nil {
		return fmt.Errorf("env file: %w", err)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	in.SetEnv(WorkspaceEnvPathVar, absPath)
	return nil
}

func writeKeyValueEnvFile(path string, vars map[string]string) error {
	if len(vars) == 0 {
		return os.WriteFile(path, []byte{}, 0o644)
	}
	var b strings.Builder
	for k, v := range vars {
		if strings.TrimSpace(k) == "" {
			continue
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(escapeEnvFileValue(v))
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func escapeEnvFileValue(s string) string {
	if s == "" {
		return ""
	}
	needsQuote := strings.ContainsAny(s, " \t\n\"'#=") || strings.HasPrefix(s, " ")
	if !needsQuote {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
