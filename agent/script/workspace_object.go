package script

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// MaybePullObjectWorkspace 若 WORKSPACE_BACKEND=object_storage 且 WORKSPACE_SYNC=1，从 WORKSPACE_URI 拉取 tar.gz 到 sharedDir。
func MaybePullObjectWorkspace(sharedDir string, env map[string]string) error {
	if !objectWorkspaceSyncEnabled(env) {
		return nil
	}
	uri := strings.TrimSpace(env["WORKSPACE_URI"])
	if uri == "" {
		return fmt.Errorf("WORKSPACE_SYNC=1 但 WORKSPACE_URI 为空")
	}
	return PullWorkspaceTar(uri, sharedDir)
}

// MaybePushObjectWorkspace 成功结束后上传 sharedDir 为 tar.gz。
func MaybePushObjectWorkspace(sharedDir string, env map[string]string) error {
	if !objectWorkspaceSyncEnabled(env) {
		return nil
	}
	uri := strings.TrimSpace(env["WORKSPACE_URI"])
	if uri == "" {
		return fmt.Errorf("WORKSPACE_SYNC=1 但 WORKSPACE_URI 为空")
	}
	return PushWorkspaceTar(sharedDir, uri)
}

func objectWorkspaceSyncEnabled(env map[string]string) bool {
	if env == nil {
		return false
	}
	backend := strings.TrimSpace(strings.ToLower(env["WORKSPACE_BACKEND"]))
	sync := strings.TrimSpace(env["WORKSPACE_SYNC"])
	return backend == "object_storage" && (sync == "1" || strings.EqualFold(sync, "true"))
}

// PullWorkspaceTar GET uri → 解压到 destDir（已存在则合并覆盖）。
func PullWorkspaceTar(uri, destDir string) error {
	if err := validateHTTPWorkspaceURI(uri); err != nil {
		return err
	}
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Get(uri)
	if err != nil {
		return fmt.Errorf("workspace pull GET: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		// 首步尚未上传：空目录即可
		return os.MkdirAll(destDir, 0o755)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("workspace pull HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	return untarGz(resp.Body, destDir)
}

// PushWorkspaceTar 打包 destDir → PUT uri。
func PushWorkspaceTar(srcDir, uri string) error {
	if err := validateHTTPWorkspaceURI(uri); err != nil {
		return err
	}
	if st, err := os.Stat(srcDir); err != nil || !st.IsDir() {
		return fmt.Errorf("workspace push: shared dir 不可用: %s", srcDir)
	}
	pr, pw := io.Pipe()
	errCh := make(chan error, 1)
	go func() {
		errCh <- tarGzDir(srcDir, pw)
		_ = pw.Close()
	}()

	req, err := http.NewRequest(http.MethodPut, uri, pr)
	if err != nil {
		_ = pr.Close()
		return err
	}
	req.Header.Set("Content-Type", "application/gzip")
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	packErr := <-errCh
	if err != nil {
		return fmt.Errorf("workspace push PUT: %w", err)
	}
	defer resp.Body.Close()
	if packErr != nil {
		return packErr
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("workspace push HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// DeleteWorkspaceObject best-effort DELETE。
func DeleteWorkspaceObject(uri string) error {
	if err := validateHTTPWorkspaceURI(uri); err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	req, err := http.NewRequest(http.MethodDelete, uri, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || (resp.StatusCode >= 200 && resp.StatusCode < 300) {
		return nil
	}
	return fmt.Errorf("workspace delete HTTP %d", resp.StatusCode)
}

func validateHTTPWorkspaceURI(uri string) error {
	u := strings.TrimSpace(uri)
	if !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
		return fmt.Errorf("WORKSPACE_URI 仅支持 http/https，当前=%q", uri)
	}
	return nil
}

func tarGzDir(root string, w io.Writer) error {
	gw := gzip.NewWriter(w)
	tw := tar.NewWriter(gw)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, f)
		_ = f.Close()
		return copyErr
	})
	if err != nil {
		_ = tw.Close()
		_ = gw.Close()
		return err
	}
	if err := tw.Close(); err != nil {
		_ = gw.Close()
		return err
	}
	return gw.Close()
}

func untarGz(r io.Reader, dest string) error {
	gr, err := gzip.NewReader(r)
	if err != nil {
		return err
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		target := filepath.Join(dest, filepath.Clean(hdr.Name))
		if !strings.HasPrefix(target, filepath.Clean(dest)+string(os.PathSeparator)) && target != filepath.Clean(dest) {
			return fmt.Errorf("workspace untar: 路径越界 %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg, tar.TypeRegA:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(f, tr)
			_ = f.Close()
			if copyErr != nil {
				return copyErr
			}
		}
	}
}
