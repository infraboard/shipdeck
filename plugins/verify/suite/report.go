package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const suiteReportLogLimit = 32 * 1024

type suiteCase struct {
	Name      string `json:"name"`
	Method    string `json:"method"`
	URL       string `json:"url"`
	Expect    string `json:"expect"`
	Actual    string `json:"actual"`
	Passed    bool   `json:"passed"`
	ElapsedMs int    `json:"elapsed_ms"`
	Detail    string `json:"detail,omitempty"`
}

// locateSuiteReport 只找套件留下的报告文件，不解析内容。
// declared 非空时只认契约里的相对路径；否则认 report.html / report.md / report.txt。
func locateSuiteReport(dir, declared string) string {
	names := []string{"report.html", "report.htm", "report.md", "report.markdown", "report.txt"}
	if strings.TrimSpace(declared) != "" {
		names = []string{declared}
	}
	for _, name := range names {
		path, err := reportPathWithin(dir, name)
		if err != nil {
			continue
		}
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		return path
	}
	return ""
}

func reportPathWithin(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "..") {
		return "", fmt.Errorf("report path escapes the suite directory")
	}
	root, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	path := filepath.Join(root, filepath.FromSlash(name))
	rel, err := filepath.Rel(root, path)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("report path escapes the suite directory")
	}
	return path, nil
}

func reportFormat(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html", ".htm":
		return "html"
	case ".md", ".markdown":
		return "markdown"
	default:
		return "text"
	}
}

func reportContentType(path string) string {
	switch reportFormat(path) {
	case "html":
		return "text/html; charset=utf-8"
	case "markdown":
		return "text/markdown; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}

// noteSuiteReport 只记下文件名和格式。正文在对象存储，不写进证据 payload。
func noteSuiteReport(body EvidenceBody, path string) EvidenceBody {
	if path == "" {
		return body
	}
	if body.Payload == nil {
		body.Payload = map[string]any{}
	}
	body.Payload["report_name"] = filepath.Base(path)
	body.Payload["report_format"] = reportFormat(path)
	return body
}

// writeSuiteTranscript 把每次请求的命令和响应写到插件标准输出，任务终端里的这段就是执行日志。
func writeSuiteTranscript(w io.Writer, dir string) {
	if w == nil {
		return
	}
	cases, log := readSuiteReport(dir)
	if len(cases) == 0 && strings.TrimSpace(log) == "" {
		return
	}
	fmt.Fprintln(w, "----- suite cases -----")
	for _, item := range cases {
		mark := "PASS"
		if !item.Passed {
			mark = "FAIL"
		}
		fmt.Fprintf(w, "%s %s %s %s %s elapsed_ms=%d\n", mark, item.Name, item.Method, item.URL, item.Actual, item.ElapsedMs)
		if item.Detail != "" {
			fmt.Fprintf(w, "  %s\n", item.Detail)
		}
	}
	if strings.TrimSpace(log) != "" {
		fmt.Fprintln(w, "----- suite log -----")
		fmt.Fprintln(w, log)
	}
}

func readSuiteReport(dir string) ([]suiteCase, string) {
	// 套件自己写下的用例优先。curl 跟踪只在套件没有写报告时补上，避免同一条请求记两次。
	cases := readSuiteCases(filepath.Join(dir, "shipdeck-verify-cases.tsv"))
	log := readSuiteLog(filepath.Join(dir, "shipdeck-verify.log"))
	if len(cases) == 0 {
		cases = readSuiteCases(filepath.Join(dir, "shipdeck-curl-cases.tsv"))
	}
	if strings.TrimSpace(log) == "" {
		log = readSuiteLog(filepath.Join(dir, "shipdeck-curl.log"))
	}
	return cases, log
}

func readSuiteCases(path string) []suiteCase {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var cases []suiteCase
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 7 {
			continue
		}
		elapsed, _ := strconv.Atoi(strings.TrimSpace(cols[6]))
		item := suiteCase{
			Name:      strings.TrimSpace(cols[0]),
			Method:    strings.TrimSpace(cols[1]),
			URL:       strings.TrimSpace(cols[2]),
			Expect:    strings.TrimSpace(cols[3]),
			Actual:    strings.TrimSpace(cols[4]),
			Passed:    strings.TrimSpace(cols[5]) == "1",
			ElapsedMs: elapsed,
		}
		if len(cols) > 7 {
			item.Detail = strings.TrimSpace(cols[7])
		}
		if item.Name == "" && item.URL == "" {
			continue
		}
		cases = append(cases, item)
	}
	if sc.Err() != nil {
		return nil
	}
	return cases
}

func readSuiteLog(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	text := strings.TrimSpace(string(raw))
	if len(text) > suiteReportLogLimit {
		text = text[:suiteReportLogLimit]
	}
	return text
}
