package main

import (
	"archive/tar"
	"encoding/json"
	"fmt"
	"io"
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

	skipped := false
	var digest string
	if cfg.SkipIfUnchanged {
		if d, ok := cfg.trySkipUnchanged(); ok {
			skipped = true
			digest = d
			fmt.Printf("[image_push] skip: target already at digest %s (content unchanged)\n", digest)
		}
	}

	if !skipped {
		switch cfg.Mode {
		case "copy", "remote":
			digest, err = cfg.runCopy()
		case "local":
			digest, err = cfg.runLocalPush()
		case "oci":
			digest, err = cfg.runOCIPush()
		default:
			err = fmt.Errorf("unsupported mode %q (use copy|local|oci)", cfg.Mode)
		}
		if err != nil {
			_ = common.WriteOutputEnv(map[string]string{
				"status": "failed",
				"mode":   cfg.Mode,
				"error":  err.Error(),
			})
			common.Fatal(err)
		}
	}

	out := map[string]string{
		"status":       "succeeded",
		"mode":         cfg.Mode,
		"source_image": cfg.SourceImage,
		"target_image": cfg.TargetImage,
		"image_digest": digest,
		"skipped":      fmt.Sprintf("%v", skipped),
	}
	if err := common.WriteOutputEnv(out); err != nil {
		common.Fatal(err)
	}
	fmt.Printf("[image_push] ok mode=%s target=%s digest=%s skipped=%v\n", cfg.Mode, cfg.TargetImage, digest, skipped)
}

type config struct {
	Mode            string
	SourceImage     string
	TargetImage     string
	OCIPath         string
	RegistryUser    string
	RegistryPass    string
	RegistryHost    string
	Insecure        bool
	SkipIfUnchanged bool
}

func loadConfig() (*config, error) {
	mode := strings.ToLower(common.Env("mode", "copy"))
	src := common.Env("source_image", "")
	dst := common.Env("target_image", "")
	oci := common.Env("oci_path", "")
	shared := common.Env("SHARED_MOUNT", "/workspace/shared")

	switch mode {
	case "copy", "remote":
		if src == "" || dst == "" {
			return nil, fmt.Errorf("mode=copy requires source_image and target_image")
		}
	case "local":
		if src == "" {
			return nil, fmt.Errorf("mode=local requires source_image (local docker image)")
		}
		if dst == "" {
			dst = src
		}
	case "oci":
		if oci == "" || dst == "" {
			return nil, fmt.Errorf("mode=oci requires oci_path and target_image")
		}
		if !filepath.IsAbs(oci) {
			oci = filepath.Join(shared, oci)
		}
	}

	cfg := &config{
		Mode:            mode,
		SourceImage:     src,
		TargetImage:     dst,
		OCIPath:         oci,
		RegistryUser:    common.Env("registry_username", common.Env("REGISTRY_USERNAME", "")),
		RegistryPass:    common.Env("registry_password", common.Env("REGISTRY_PASSWORD", "")),
		RegistryHost:    common.Env("registry_host", ""),
		Insecure:        common.EnvBool("insecure", false),
		SkipIfUnchanged: common.EnvBool("skip_if_unchanged", true),
	}
	if cfg.RegistryHost == "" && cfg.TargetImage != "" {
		cfg.RegistryHost = registryHostFromImage(cfg.TargetImage)
	}
	return cfg, nil
}

func registryHostFromImage(image string) string {
	image = strings.TrimPrefix(image, "docker://")
	if i := strings.IndexByte(image, '/'); i > 0 {
		host := image[:i]
		if strings.Contains(host, ".") || strings.Contains(host, ":") || host == "localhost" {
			return host
		}
	}
	return "docker.io"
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
	return os.WriteFile(filepath.Join(dir, "config.json"), b, 0o600)
}

// trySkipUnchanged compares content digests (not tags). Returns digest + true when target
// name:tag already points to the same content as source.
func (c *config) trySkipUnchanged() (string, bool) {
	src := c.resolveSourceDigest()
	if src == "" {
		fmt.Println("[image_push] skip_if_unchanged: cannot resolve source digest, will push")
		return "", false
	}
	dst := craneDigestRef(c.TargetImage, c.Insecure)
	if dst == "" {
		fmt.Println("[image_push] skip_if_unchanged: target digest missing (new tag or unreachable), will push")
		return "", false
	}
	if !digestsEqual(src, dst) {
		fmt.Printf("[image_push] skip_if_unchanged: digest differs src=%s dst=%s, will push\n",
			normalizeDigest(src), normalizeDigest(dst))
		return "", false
	}
	return normalizeDigest(src), true
}

func (c *config) resolveSourceDigest() string {
	switch c.Mode {
	case "copy", "remote":
		return craneDigestRef(c.SourceImage, c.Insecure)
	case "local":
		return localImageContentDigest(c.SourceImage, c.TargetImage)
	case "oci":
		return ociContentDigest(c.OCIPath, c.Insecure)
	default:
		return ""
	}
}

func (c *config) runCopy() (string, error) {
	args := []string{"copy"}
	if c.Insecure {
		args = append(args, "--insecure")
	}
	args = append(args, c.SourceImage, c.TargetImage)
	if err := run("crane", args...); err != nil {
		return "", err
	}
	return craneDigestRef(c.TargetImage, c.Insecure), nil
}

func (c *config) runLocalPush() (string, error) {
	if _, err := os.Stat("/var/run/docker.sock"); err != nil {
		return "", fmt.Errorf("mode=local requires docker.sock (set runner mount_docker_sock=true): %w", err)
	}
	if c.TargetImage != "" && c.TargetImage != c.SourceImage {
		if err := run("docker", "tag", c.SourceImage, c.TargetImage); err != nil {
			return "", err
		}
	}
	target := c.TargetImage
	if target == "" {
		target = c.SourceImage
	}
	if err := run("docker", "push", target); err != nil {
		return "", err
	}
	return dockerDigest(target), nil
}

func (c *config) runOCIPush() (string, error) {
	path, cleanup, err := prepareOCIPath(c.OCIPath)
	if err != nil {
		return "", err
	}
	if cleanup != nil {
		defer cleanup()
	}
	args := []string{"push"}
	if c.Insecure {
		args = append(args, "--insecure")
	}
	// BuildKit type=oci 产出的 layout 含 index.json；多镜像时需 --index。
	if needsCraneIndex(path) {
		args = append(args, "--index")
	}
	args = append(args, path, c.TargetImage)
	if err := run("crane", args...); err != nil {
		return "", err
	}
	return craneDigestRef(c.TargetImage, c.Insecure), nil
}

// prepareOCIPath 将 BuildKit OCI layout（目录或 tar）规范化为 crane 可 push 的目录。
// crane：目录=OCI layout；文件=docker save tar（需 manifest.json）。
func prepareOCIPath(ociPath string) (path string, cleanup func(), err error) {
	st, err := os.Stat(ociPath)
	if err != nil {
		return "", nil, fmt.Errorf("oci_path: %w", err)
	}
	if st.IsDir() {
		if _, err := os.Stat(filepath.Join(ociPath, "oci-layout")); err != nil {
			return "", nil, fmt.Errorf("oci_path dir missing oci-layout: %s", ociPath)
		}
		return ociPath, nil, nil
	}
	// 文件：可能是 OCI layout tar（含 index.json）或 docker save tar（含 manifest.json）
	f, err := os.Open(ociPath)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	tr := tar.NewReader(f)
	hasOCI, hasDocker := false, false
	for {
		hdr, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", nil, fmt.Errorf("read oci tar: %w", e)
		}
		name := strings.TrimPrefix(hdr.Name, "./")
		switch name {
		case "oci-layout", "index.json":
			hasOCI = true
		case "manifest.json":
			hasDocker = true
		}
	}
	if hasDocker && !hasOCI {
		// docker save tar：crane 可直接 push 文件
		return ociPath, nil, nil
	}
	if !hasOCI {
		return "", nil, fmt.Errorf("oci_path is neither OCI layout tar nor docker save tar: %s", ociPath)
	}
	tmp, err := os.MkdirTemp("", "oci-layout-*")
	if err != nil {
		return "", nil, err
	}
	cleanup = func() { _ = os.RemoveAll(tmp) }
	if err := extractTarFile(ociPath, tmp); err != nil {
		cleanup()
		return "", nil, err
	}
	return tmp, cleanup, nil
}

func extractTarFile(tarPath, dest string) error {
	f, err := os.Open(tarPath)
	if err != nil {
		return err
	}
	defer f.Close()
	tr := tar.NewReader(f)
	for {
		hdr, e := tr.Next()
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		name := filepath.Clean(strings.TrimPrefix(hdr.Name, "./"))
		if name == "." || strings.HasPrefix(name, "..") {
			continue
		}
		target := filepath.Join(dest, name)
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		}
	}
}

func needsCraneIndex(ociDir string) bool {
	b, err := os.ReadFile(filepath.Join(ociDir, "index.json"))
	if err != nil {
		return false
	}
	var idx struct {
		Manifests []json.RawMessage `json:"manifests"`
	}
	if err := json.Unmarshal(b, &idx); err != nil {
		return false
	}
	return len(idx.Manifests) > 1
}

func run(bin string, args ...string) error {
	fmt.Printf("[image_push] %s %s\n", bin, strings.Join(args, " "))
	cmd := exec.Command(bin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()
	return cmd.Run()
}

func craneDigestRef(image string, insecure bool) string {
	args := []string{"digest"}
	if insecure {
		args = append(args, "--insecure")
	}
	args = append(args, image)
	out, err := exec.Command("crane", args...).CombinedOutput()
	if err != nil {
		return ""
	}
	return normalizeDigest(string(out))
}

func ociContentDigest(path string, insecure bool) string {
	layout, cleanup, err := prepareOCIPath(path)
	if err != nil {
		return ""
	}
	if cleanup != nil {
		defer cleanup()
	}
	// crane digest on OCI layout directory via oci: prefix is unreliable on older crane;
	// push path already normalizes to a directory — read index digest from layout if needed.
	if d := craneDigestRef("oci:"+layout, insecure); d != "" {
		return d
	}
	args := []string{"digest", "--tarball", path}
	if insecure {
		args = append(args, "--insecure")
	}
	out, err := exec.Command("crane", args...).CombinedOutput()
	if err != nil {
		return ""
	}
	return normalizeDigest(string(out))
}

// localImageContentDigest returns a registry-comparable digest when known.
// Prefer RepoDigests (content already pushed); otherwise empty → force push.
func localImageContentDigest(source, target string) string {
	out, err := exec.Command("docker", "image", "inspect", "--format", "{{json .RepoDigests}}", source).CombinedOutput()
	if err != nil {
		return ""
	}
	var digests []string
	if err := json.Unmarshal(out, &digests); err != nil {
		return ""
	}
	targetHostRepo := stripTag(target)
	sourceHostRepo := stripTag(source)
	for _, ref := range digests {
		ref = strings.TrimSpace(ref)
		at := strings.LastIndex(ref, "@")
		if at < 0 {
			continue
		}
		name, dig := ref[:at], normalizeDigest(ref[at+1:])
		if dig == "" {
			continue
		}
		// Prefer digest recorded for the target repository
		if targetHostRepo != "" && (name == targetHostRepo || strings.HasPrefix(name, targetHostRepo+"@")) {
			return dig
		}
		if sourceHostRepo != "" && name == sourceHostRepo {
			return dig
		}
	}
	// Any RepoDigest is still a content hash — usable when comparing to remote target
	for _, ref := range digests {
		if at := strings.LastIndex(ref, "@"); at >= 0 {
			if d := normalizeDigest(ref[at+1:]); d != "" {
				return d
			}
		}
	}
	return ""
}

func dockerDigest(image string) string {
	out, err := exec.Command("docker", "image", "inspect", "--format", "{{index .RepoDigests 0}}", image).CombinedOutput()
	if err != nil {
		return ""
	}
	return normalizeDigest(string(out))
}

func stripTag(image string) string {
	image = strings.TrimPrefix(strings.TrimSpace(image), "docker://")
	if image == "" {
		return ""
	}
	// digest ref
	if i := strings.Index(image, "@"); i >= 0 {
		return image[:i]
	}
	// tag: last : after last /
	slash := strings.LastIndex(image, "/")
	colon := strings.LastIndex(image, ":")
	if colon > slash {
		return image[:colon]
	}
	return image
}

func normalizeDigest(d string) string {
	d = strings.TrimSpace(d)
	if d == "" {
		return ""
	}
	if i := strings.LastIndex(d, "@"); i >= 0 {
		d = d[i+1:]
	}
	d = strings.TrimSpace(strings.ToLower(d))
	if !strings.HasPrefix(d, "sha256:") && len(d) == 64 {
		d = "sha256:" + d
	}
	return d
}

func digestsEqual(a, b string) bool {
	a, b = normalizeDigest(a), normalizeDigest(b)
	return a != "" && a == b
}
