package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// uploadSuiteReport 把套件留下的文件原样放进该环境的对象存储。
// 没有 environment_id，或环境没有对象存储时，返回空引用，不把正文塞进证据。
func uploadSuiteReport(p runParams, localPath string) (string, error) {
	localPath = strings.TrimSpace(localPath)
	if localPath == "" {
		return "", nil
	}
	if strings.TrimSpace(p.EnvironmentID) == "" {
		fmt.Printf("report file %s exists but environment_id is empty, skip object storage\n", filepath.Base(localPath))
		return "", nil
	}
	info, err := os.Stat(localPath)
	if err != nil {
		return "", err
	}
	reqBody := map[string]any{
		"environment_id":   p.EnvironmentID,
		"namespace":        p.Namespace,
		"kind":             "misc",
		"digest":           p.Digest,
		"pipeline_task_id": p.PipelineTaskID,
		"filename":         filepath.Base(localPath),
		"content_type":     reportContentType(localPath),
		"content_length":   info.Size(),
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}
	url := strings.TrimRight(p.ServerURL, "/") + "/api/devops-server/v1/artifact/evidence/upload-url"
	out, err := postJSON(p.APIToken, url, raw)
	if err != nil {
		if strings.Contains(err.Error(), "OBJECT_STORAGE_NOT_CONFIGURED") {
			fmt.Printf("skip report upload: %v\n", err)
			return "", nil
		}
		return "", err
	}
	uploadURL, _ := out["upload_url"].(string)
	rawRef, _ := out["raw_ref"].(string)
	if uploadURL == "" || rawRef == "" {
		return "", fmt.Errorf("upload-url response missing upload_url/raw_ref")
	}
	headers := map[string]string{}
	if h, ok := out["headers"].(map[string]any); ok {
		for k, v := range h {
			headers[k] = fmt.Sprint(v)
		}
	}
	if err := putReportFile(uploadURL, localPath, reportContentType(localPath), headers); err != nil {
		return "", err
	}
	fmt.Printf("report uploaded %s\n", rawRef)
	return rawRef, nil
}

func postJSON(token, url string, body []byte) (map[string]any, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upload-url %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func putReportFile(uploadURL, localPath, contentType string, headers map[string]string) error {
	data, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return err
	}
	for k, v := range headers {
		lk := strings.ToLower(strings.TrimSpace(k))
		if lk == "content-length" || lk == "transfer-encoding" || lk == "content-encoding" {
			continue
		}
		req.Header.Set(k, v)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("put report %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return nil
}
