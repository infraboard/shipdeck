package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/infraboard/shipdeck/plugins/container/common"
)

func main() {
	cfg, err := loadConfig()
	if err != nil {
		common.Fatal(err)
	}
	if err := cfg.writeDockerAuth(); err != nil {
		common.Fatal(err)
	}
	cfg.warnBuildCache()

	metaFile := "/tmp/buildkit-meta.json"
	args, err := cfg.buildArgs(metaFile)
	if err != nil {
		common.Fatal(err)
	}

	bin := common.Env("BUILDCTL_BIN", "buildctl-daemonless.sh")
	fmt.Printf("[image_build] %s %s\n", bin, strings.Join(args, " "))
	cmd := exec.Command(bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = cfg.withBuildkitdEnv(os.Environ())
	if err := cmd.Run(); err != nil {
		_ = common.WriteOutputEnv(map[string]string{
			"status": "failed",
			"image":  cfg.Image,
			"error":  err.Error(),
		})
		common.Fatal(fmt.Errorf("buildkit build failed: %w", err))
	}

	digest := readDigest(metaFile)
	out := map[string]string{
		"status":       "succeeded",
		"image":        cfg.Image,
		"image_digest": digest,
		"pushed":       fmt.Sprintf("%v", cfg.Push),
		"context_path": cfg.ContextPath,
	}
	if cfg.OCIDest != "" {
		out["oci_path"] = cfg.OCIDest
	}
	if err := common.WriteOutputEnv(out); err != nil {
		common.Fatal(err)
	}
	fmt.Printf("[image_build] ok image=%s digest=%s\n", cfg.Image, digest)
}

type config struct {
	ContextPath      string
	DockerfilePath   string
	Image            string
	Push             bool
	Target           string
	Platform         string
	BuildArgs        map[string]string
	RegistryUser     string
	RegistryPass     string
	RegistryHost     string
	OCIDest          string
	Insecure         bool
	EnableBuildCache bool
	CacheRef         string
}

func loadConfig() (*config, error) {
	shared := common.Env("SHARED_MOUNT", "/workspace/shared")
	ctx := common.Env("context_path", "")
	if ctx == "" {
		return nil, fmt.Errorf("context_path is required (repo/service path under shared mount)")
	}
	if !filepath.IsAbs(ctx) {
		ctx = filepath.Join(shared, ctx)
	}
	ctx = filepath.Clean(ctx)
	if st, err := os.Stat(ctx); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("context_path not a directory: %s", ctx)
	}

	df := common.Env("dockerfile_path", "Dockerfile")
	image := common.Env("image", "")
	if image == "" {
		return nil, fmt.Errorf("image is required (e.g. registry.example.com/app:tag)")
	}

	cfg := &config{
		ContextPath:      ctx,
		DockerfilePath:   df,
		Image:            image,
		Push:             common.EnvBool("push", false),
		Target:           common.Env("target", ""),
		Platform:         common.Env("platform", ""),
		BuildArgs:        parseBuildArgs(common.Env("build_args", "")),
		RegistryUser:     common.Env("registry_username", common.Env("REGISTRY_USERNAME", "")),
		RegistryPass:     common.Env("registry_password", common.Env("REGISTRY_PASSWORD", "")),
		RegistryHost:     common.Env("registry_host", ""),
		OCIDest:          common.Env("oci_output_path", ""),
		Insecure:         common.EnvBool("insecure", false),
		EnableBuildCache: common.EnvBool("enable_build_cache", true),
		CacheRef:         strings.TrimSpace(common.Env("cache_ref", "")),
	}
	if cfg.OCIDest != "" && !filepath.IsAbs(cfg.OCIDest) {
		cfg.OCIDest = filepath.Join(shared, cfg.OCIDest)
	}
	if cfg.RegistryHost == "" {
		cfg.RegistryHost = registryHostFromImage(image)
	}
	return cfg, nil
}

func (c *config) warnBuildCache() {
	if !c.EnableBuildCache {
		fmt.Println("[image_build] enable_build_cache=false: BuildKit root may be ephemeral; dependency pulls may be slow")
		return
	}
	root := common.Env("BUILDKIT_ROOT", "/var/lib/buildkit")
	mounted := common.Env("BUILDKIT_CACHE_MOUNTED", "") == "1"
	if err := os.MkdirAll(root, 0o755); err != nil {
		fmt.Printf("[image_build] warn: cannot prepare buildkit root %s: %v\n", root, err)
		return
	}
	if mounted {
		fmt.Printf("[image_build] build cache ready: %s (agent-durable)\n", root)
	} else {
		fmt.Printf("[image_build] warn: BUILDKIT_CACHE_MOUNTED unset — set runner mount_build_cache=true so %s survives across jobs\n", root)
	}
	fmt.Println("[image_build] tip: Dockerfile should use RUN --mount=type=cache for go/maven/pip (see BUILD_CACHE_DESIGN.md)")
}

func parseBuildArgs(raw string) map[string]string {
	raw = strings.TrimSpace(raw)
	out := map[string]string{}
	if raw == "" {
		return out
	}
	if strings.HasPrefix(raw, "{") {
		_ = json.Unmarshal([]byte(raw), &out)
		return out
	}
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\n", ",")
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out
}

func registryHostFromImage(image string) string {
	// registry.example.com/ns/name:tag → registry.example.com
	image = strings.TrimPrefix(image, "docker://")
	if i := strings.IndexByte(image, '/'); i > 0 {
		host := image[:i]
		if strings.Contains(host, ".") || strings.Contains(host, ":") || host == "localhost" {
			return host
		}
	}
	return "docker.io"
}

// withBuildkitdEnv ensures buildkitd can pull FROM insecure/HTTP registries
// (e.g. local 127.0.0.1:5001 base images) when image push also uses insecure.
func (c *config) withBuildkitdEnv(env []string) []string {
	hosts := map[string]struct{}{}
	add := func(h string) {
		h = strings.TrimSpace(h)
		if h == "" {
			return
		}
		hosts[h] = struct{}{}
	}
	if c.Insecure && c.RegistryHost != "" {
		add(c.RegistryHost)
	}
	// Local e2e / loopback registries used as Dockerfile FROM bases.
	add("127.0.0.1:5001")
	add("localhost:5001")
	if extra := common.Env("BUILDKIT_INSECURE_REGISTRIES", ""); extra != "" {
		for _, h := range strings.Split(extra, ",") {
			add(h)
		}
	}
	if len(hosts) == 0 {
		return env
	}
	var b strings.Builder
	b.WriteString("# generated by image_build for HTTP/insecure registry pulls\n")
	for h := range hosts {
		fmt.Fprintf(&b, "[registry.%q]\n  http = true\n  insecure = true\n\n", h)
	}
	cfgPath := "/tmp/image_build_buildkitd.toml"
	if err := os.WriteFile(cfgPath, []byte(b.String()), 0o644); err != nil {
		fmt.Printf("[image_build] warn: write buildkitd config: %v\n", err)
		return env
	}
	fmt.Printf("[image_build] buildkitd registry config: %s (%d hosts)\n", cfgPath, len(hosts))

	out := make([]string, 0, len(env)+1)
	found := false
	for _, e := range env {
		if strings.HasPrefix(e, "BUILDKITD_FLAGS=") {
			v := strings.TrimPrefix(e, "BUILDKITD_FLAGS=")
			if !strings.Contains(v, "--config") {
				v = strings.TrimSpace(v + " --config=" + cfgPath)
			}
			out = append(out, "BUILDKITD_FLAGS="+v)
			found = true
			continue
		}
		out = append(out, e)
	}
	if !found {
		out = append(out, "BUILDKITD_FLAGS=--config="+cfgPath)
	}
	return out
}

func (c *config) writeDockerAuth() error {
	if c.RegistryUser == "" || c.RegistryPass == "" {
		return nil
	}
	home := common.Env("HOME", "/root")
	dir := filepath.Join(home, ".docker")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	auth := map[string]any{
		"auths": map[string]any{
			c.RegistryHost: map[string]string{
				"username": c.RegistryUser,
				"password": c.RegistryPass,
			},
		},
	}
	b, _ := json.Marshal(auth)
	path := filepath.Join(dir, "config.json")
	return os.WriteFile(path, b, 0o600)
}

func (c *config) buildArgs(metaFile string) ([]string, error) {
	dfDir := c.ContextPath
	dfName := c.DockerfilePath
	if filepath.IsAbs(c.DockerfilePath) {
		dfDir = filepath.Dir(c.DockerfilePath)
		dfName = filepath.Base(c.DockerfilePath)
	} else if strings.Contains(c.DockerfilePath, string(filepath.Separator)) {
		dfDir = filepath.Join(c.ContextPath, filepath.Dir(c.DockerfilePath))
		dfName = filepath.Base(c.DockerfilePath)
	}

	args := []string{
		"build",
		"--frontend", "dockerfile.v0",
		"--local", "context=" + c.ContextPath,
		"--local", "dockerfile=" + dfDir,
		"--opt", "filename=" + dfName,
		"--metadata-file", metaFile,
	}
	if c.Target != "" {
		args = append(args, "--opt", "target="+c.Target)
	}
	if c.Platform != "" {
		args = append(args, "--opt", "platform="+c.Platform)
	}
	for k, v := range c.BuildArgs {
		args = append(args, "--opt", "build-arg:"+k+"="+v)
	}
	if c.CacheRef != "" {
		imp := "type=registry,ref=" + c.CacheRef
		exp := "type=registry,ref=" + c.CacheRef + ",mode=max"
		if c.Insecure {
			imp += ",registry.insecure=true"
			exp += ",registry.insecure=true"
		}
		args = append(args, "--import-cache", imp, "--export-cache", exp)
	}

	var outputs []string
	switch {
	case c.Push:
		out := fmt.Sprintf("type=image,name=%s,push=true", c.Image)
		if c.Insecure {
			out += ",registry.insecure=true"
		}
		outputs = append(outputs, out)
	case c.OCIDest != "":
		if err := os.MkdirAll(filepath.Dir(c.OCIDest), 0o755); err != nil {
			return nil, err
		}
		outputs = append(outputs, "type=oci,dest="+c.OCIDest)
	default:
		// 未推送时载入 Agent 宿主机 Docker（需 mount_docker_sock=true）
		outputs = append(outputs, fmt.Sprintf("type=docker,name=%s", c.Image))
	}
	if c.OCIDest != "" && c.Push {
		if err := os.MkdirAll(filepath.Dir(c.OCIDest), 0o755); err != nil {
			return nil, err
		}
		outputs = append(outputs, "type=oci,dest="+c.OCIDest)
	}
	for _, o := range outputs {
		args = append(args, "--output", o)
	}
	return args, nil
}

func readDigest(metaFile string) string {
	b, err := os.ReadFile(metaFile)
	if err != nil {
		return ""
	}
	var meta map[string]any
	if err := json.Unmarshal(b, &meta); err != nil {
		return ""
	}
	if v, ok := meta["containerimage.digest"].(string); ok {
		return v
	}
	return ""
}
