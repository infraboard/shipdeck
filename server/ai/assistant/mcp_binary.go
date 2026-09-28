package assistant

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// MCPBinaryEnvDir 预编译二进制目录（默认仓库根 dist/）。
const MCPBinaryEnvDir = "SHIPDECK_MCP_BIN_DIR"

// ResolveMCPBinaryDir 返回 MCP 二进制搜索目录。
func ResolveMCPBinaryDir() string {
	if d := strings.TrimSpace(os.Getenv(MCPBinaryEnvDir)); d != "" {
		return d
	}
	return "dist"
}

// ResolveMCPBinaryPath 按 GOOS/GOARCH 查找可下载的 shipdeck-mcp。
// 优先 shipdeck-mcp-{os}-{arch}[.exe]，否则回落 shipdeck-mcp[.exe]。
func ResolveMCPBinaryPath(goos, goarch string) (path string, ok bool) {
	goos = strings.TrimSpace(goos)
	goarch = strings.TrimSpace(goarch)
	if goos == "" {
		goos = runtime.GOOS
	}
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	dir := ResolveMCPBinaryDir()
	var candidates []string
	if goos == "windows" {
		candidates = []string{
			filepath.Join(dir, fmt.Sprintf("shipdeck-mcp-%s-%s.exe", goos, goarch)),
			filepath.Join(dir, "shipdeck-mcp.exe"),
			filepath.Join(dir, fmt.Sprintf("shipdeck-mcp-%s-%s", goos, goarch)),
			filepath.Join(dir, "shipdeck-mcp"),
		}
	} else {
		candidates = []string{
			filepath.Join(dir, fmt.Sprintf("shipdeck-mcp-%s-%s", goos, goarch)),
			filepath.Join(dir, "shipdeck-mcp"),
		}
	}
	for _, p := range candidates {
		st, err := os.Stat(p)
		if err == nil && !st.IsDir() && st.Size() > 0 {
			return p, true
		}
	}
	return "", false
}

// AnyMCPBinaryAvailable 目录内是否存在任意 shipdeck-mcp* 产物（供 catalog.available）。
func AnyMCPBinaryAvailable() bool {
	dir := ResolveMCPBinaryDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "shipdeck-mcp") {
			info, err := e.Info()
			if err == nil && info.Size() > 0 {
				return true
			}
		}
	}
	return false
}

// EnrichMCPInstallAvailability 根据是否有可下载产物更新 catalog 字段。
func EnrichMCPInstallAvailability(inst *AICatalogMCPInstall) {
	if inst == nil {
		return
	}
	inst.DownloadPath = "/api/devops-server/v1/assistant/mcp-binary"
	inst.Available = AnyMCPBinaryAvailable()
	if !inst.Available {
		if inst.Hint == "" {
			inst.Hint = "服务端尚未放置预编译二进制；终端用户请联系管理员，勿自行编译"
		}
	} else if !strings.Contains(inst.Hint, "下载") {
		inst.Hint = "控制台可按本机 OS/Arch 下载；command 请填下载文件的绝对路径"
	}
}
